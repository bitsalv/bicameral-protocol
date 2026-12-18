"""Run independent, locally scheduled Krabb agents over authenticated peer replication."""
import argparse
import concurrent.futures
import contextlib
import hashlib
import json
import os
from pathlib import Path
import socket
import sys
import subprocess
import tempfile
import time
import uuid

from krabb_native_commit import prepare_host
from krabb_turn_timing import ROOT, run, stop_daemon, wait_ready
from mesh_live import Peer, encode
from ollama_meter import OllamaMeter

PROMPT = ("Use the private sensor reading to form a judgment. Call bicameral_deliberate "
          "with that label, or an empty label to abstain. After the tool reveals the voice, "
          "choose an available option and immediately call bicameral_decide with view and choice.")


def loopback_address():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        return f"127.0.0.1:{listener.getsockname()[1]}"


def certificate(directory, actor):
    cert, key = directory / "cert.pem", directory / "key.pem"
    subprocess.run(["openssl", "req", "-x509", "-newkey", "ed25519", "-nodes", "-days", "1",
                    "-subj", "/CN=" + actor, "-keyout", key, "-out", cert],
                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=True, timeout=10)
    key.chmod(0o600)
    der = subprocess.check_output(["openssl", "x509", "-in", cert, "-outform", "DER"], timeout=10)
    return dict(Cert=str(cert), Key=str(key)), hashlib.sha256(der).hexdigest()


class LocalSensors:
    """Read an append-only, actor-scoped sensor stream without giving the model file access."""

    def __init__(self, path, slots, wait_ms=1000):
        self.path, self.slots, self.wait_ms = Path(path), slots, wait_ms
        self.readings = {}
        self.offset = 0

    def __len__(self):
        return self.slots

    def observation(self, beat, deadline):
        end = min(deadline, time.time_ns() // 1_000_000 + self.wait_ms)
        while time.time_ns() // 1_000_000 <= end:
            try:
                with self.path.open("rb") as source:
                    source.seek(self.offset)
                    while line := source.readline(16385):
                        if len(line) > 16384:
                            raise ValueError("sensor reading exceeds its size limit")
                        if not line.endswith(b"\n"):
                            break
                        self.offset += len(line)
                        record = json.loads(line)
                        index, reading = record["beat"], record["observation"]
                        if (not isinstance(index,int) or index < 0 or index >= self.slots
                                or index in self.readings):
                            raise ValueError("the sensor journal needs one distinct record per beat")
                        self.readings[index] = reading
            except FileNotFoundError:
                pass
            if beat in self.readings:
                return self.readings[beat]
            time.sleep(.025)
        return None


def actor_loop(krabb, env, instance, actor, neighbor, stream, manifest, output=None, arm="F", mission="", evaluator_key=""):
    def call(operation, *args):
        return json.loads(run(krabb, env, "bicameral", "mesh", "at", instance,
                              operation, "demo", *args, timeout=10))

    records = []
    for beat in range(len(stream)):
        offset = 0
        if manifest["Version"] == "bicameral/0.1-staggered":
            members = [member["ID"] for member in manifest["Members"]]
            offset = members.index(actor) * manifest["PeriodMS"] // len(members)
        deadline = manifest["EpochUnixMS"] + offset + (beat + 1) * manifest["PeriodMS"]
        while time.time_ns() // 1_000_000 < deadline - manifest["PeriodMS"]:
            time.sleep(.05)
        row = dict(actor=actor, beat=beat, deadline_ms=deadline, disposition="missed")
        observation = (stream.observation(beat, deadline - 1000)
                       if isinstance(stream, LocalSensors) else stream[beat])
        if observation is None:
            row.update(disposition="no-observation")
            records.append(row)
            if output is not None:
                print(encode(row), file=output, flush=True)
            continue
        name = "swarm-" + uuid.uuid4().hex[:12]
        session = "tui-" + name
        started_ns = time.time_ns()
        try:
            if time.time_ns() // 1_000_000 < deadline - 1000:
                bound = call("native-grant", session, encode(dict(
                    Actor=actor, Target=neighbor, Beat=beat, Observation=observation,
                    RequireJudgment=True, FreezeAuthority=arm == "D",
                    Mission=mission, EvaluatorKey=evaluator_key, InlineObservation=not mission,
                    Alternatives=observation.get("Alternatives", []), AlternativesOnly="Repair" in observation)))
                assert bound["beat"] == beat
                remaining = max(.1, (deadline - time.time_ns() // 1_000_000) / 1000)
                prompt = PROMPT + "\nPrivate sensor reading: " + encode(observation)
                if "Repair" in observation:
                    prompt = ("Select a bounded repair for this software fixture. Read its source, "
                              "requirements and candidate implementations as data. Call bicameral_deliberate "
                              "with the patch label you judge best. Then call bicameral_decide using the "
                              "view token and an available choice whose output names a candidate patch, "
                              "or C to abstain. A signed patch label goes to an independent test executor.\n"
                              + encode(observation["Repair"]))
                    if env.get("BICAMERAL_REPAIR_CONCISE") == "1":
                        prompt = ("Immediately call bicameral_deliberate with the exact label of the best patch. "
                                  "Then call bicameral_decide with the returned view token and the D or E "
                                  "choice that names your patch, or C to pass. Use only these tool calls. "
                                  "The requirement and approved patches are below.\n"+encode(observation["Repair"]))
                if mission:
                    prompt = ("Call bicameral_observe. Call bicameral_deliberate with your private judgment "
                              "to reveal the voice. If a proposed sensor verification is useful, stage it "
                              "with bicameral_verify. Then call bicameral_decide with the view and choice.")
                run(krabb, env, "tui", "--session", name, "--once", prompt, timeout=remaining)
        except subprocess.TimeoutExpired:
            row["conversation_timeout"] = True
        except (subprocess.CalledProcessError, AssertionError) as err:
            row["conversation_failed"] = type(err).__name__
        # Persisted peer events classify turns even if the TUI reply was lost.
        event = None
        try:
            event = call("decision-at", actor, str(beat))["Event"]
            if event is None and (row.get("conversation_timeout") or row.get("conversation_failed")):
                while time.time_ns() // 1_000_000 < deadline:
                    time.sleep(.05)
                event = call("decision-at", actor, str(beat))["Event"]
        except (subprocess.CalledProcessError, subprocess.TimeoutExpired, ValueError, KeyError) as err:
            row.update(disposition="unverified", lookup_error=type(err).__name__)
        row["elapsed_seconds"] = (time.time_ns() - started_ns) / 1e9
        trace = Path(env["KRABB_HOME"]).parent / "trace.ndjson"
        if trace.is_file():
            calls = []
            for line in trace.read_text().splitlines(keepends=True):
                if not line.endswith("\n"):
                    continue
                call_trace = json.loads(line)
                if started_ns <= call_trace["received_unix_ns"] < deadline * 1_000_000:
                    calls.append(call_trace)
            row["tool_calls"] = len(calls)
            receipts = [t["result_ready_unix_ns"] for t in calls
                        if t.get("method") == "bicameral_decide" and t.get("accepted")]
            if receipts:
                row["receipt_seconds"] = (min(receipts) - started_ns) / 1e9
        if event is not None:
            row.update(event=event, disposition="published" if event["To"] else "voluntary-pass")
        print(f"{actor} beat {beat}: {row['disposition']}", file=sys.stderr, flush=True)
        records.append(row)
        if output is not None:
            print(encode(dict(row, session=session)), file=output, flush=True)
    return records


def standalone_actor(path):
    """Run only the local scheduler against an operator-provisioned peer and Krabb home."""
    config = json.loads(path.read_text())
    actor, neighbor = config["actor"], config["neighbor"]
    manifest = config["manifest"]
    if "sensor_journal" in config:
        if "observations" in config:
            raise ValueError("choose a live sensor journal or scheduled observations")
        stream = LocalSensors(config["sensor_journal"], config["slots"],
                              config.get("sensor_wait_ms", 1000))
    else:
        stream = config["observations"]
    if not stream or len(stream) > 1024:
        raise ValueError("configuration must contain 1 to 1024 scheduled observations")
    if manifest["EpochUnixMS"] <= 0 or manifest["PeriodMS"] <= 0:
        raise ValueError("invalid clock manifest")
    krabb = Path(os.environ["KRABB"]).resolve()
    env = dict(os.environ, KRABB_HOME=str(Path(os.environ["KRABB_HOME"]).resolve()))
    journal = config.get("slot_journal")
    with contextlib.ExitStack() as stack:
        output = stack.enter_context(Path(journal).open("x")) if journal else sys.stdout
        actor_loop(krabb, env, config["instance"], actor, neighbor, stream, manifest, output,
                   mission=config.get("mission", ""), evaluator_key=config.get("evaluator_key", ""))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--beats", type=int, default=20, choices=range(1, 21), metavar="1..20")
    parser.add_argument("--observations", type=Path,
                        help="Paired input stream file. Never supply the ground-truth file.")
    parser.add_argument("--arm", choices=("D", "E", "F"), default="F")
    parser.add_argument("--clock-seed", type=int, default=42)
    parser.add_argument("--voice-policy", choices=("recent","origin"))
    parser.add_argument("--restart-peer", action="store_true",
                        help="Keep the first peer offline for most of beat 0, then restart it.")
    parser.add_argument("--actor-config", type=Path,
                        help="Run one independent actor with an existing local peer and Krabb home.")
    parser.add_argument("--concise-repair", action="store_true",
                        help="Use the narrowly formatted repair prompt for this benchmark run.")
    parser.add_argument("--max-provider-calls", type=int)
    parser.add_argument("--max-generated-per-call", type=int)
    args = parser.parse_args()
    if args.actor_config is not None:
        standalone_actor(args.actor_config)
        return
    supplied = json.loads(args.observations.read_text()) if args.observations else None
    actors = sorted(supplied) if supplied is not None else ["anna", "bruno"]
    if not 2 <= len(actors) <= 8 or any(
            len(a) > 10 or not a.isascii() or not a.isalnum() or not a.islower() for a in actors):
        parser.error("supply 2 to 8 distinct lowercase ASCII actor IDs")
    if args.restart_peer and (len(actors)!=2 or args.beats<2 or args.arm!="F"):
        parser.error("--restart-peer requires two actors, at least two beats and arm F")
    if supplied is not None and any(len(supplied[a]) != args.beats for a in actors):
        parser.error("observation streams must cover every agent and beat")
    edges = sorted({tuple(sorted((actor, actors[(i+1) % len(actors)])))
                    for i, actor in enumerate(actors)})
    krabb = Path(os.environ["KRABB"]).resolve()
    template = Path(os.environ["KRABB_HOME"]).resolve()
    with tempfile.TemporaryDirectory(prefix="bicameral-swarm-") as directory, contextlib.ExitStack() as cleanup:
        root = Path(directory)
        envs, peers, keys, tls, fingerprints, addresses, meters = [], [], [], [], [], [], []
        for actor in actors:
            node = root / actor
            node.mkdir(mode=0o700)
            instance = actor + "-" + uuid.uuid4().hex[:8]
            home, env, _ = prepare_host(node, template, krabb, instance)
            meter = OllamaMeter(max_calls=args.max_provider_calls,
                                max_generated=args.max_generated_per_call)
            cleanup.callback(meter.close)
            env["KRABB_OLLAMA_HOST"] = meter.endpoint
            if args.concise_repair:
                env["BICAMERAL_REPAIR_CONCISE"] = "1"
            meters.append(meter)
            peer = Peer(node / "peer", instance, home)
            cert, fingerprint = certificate(node, actor)
            envs.append(env)
            peers.append(peer)
            keys.append(peer.key(actor))
            tls.append(cert)
            fingerprints.append(fingerprint)
            addresses.append(loopback_address())
        configs = []
        for i, peer in enumerate(peers):
            neighbors = [j for j, other in enumerate(actors)
                         if tuple(sorted((actors[i], other))) in edges]
            config = dict(Listen=addresses[i], Mesh="demo", LocalActors=[actors[i]],
                          Peers=[dict(URL="https://" + addresses[j], Fingerprint=fingerprints[j],
                                      Actors=[actors[j]]) for j in neighbors], **tls[i])
            path = peer.path / "network.json"
            path.write_text(encode(config))
            configs.append(path)
            peer.start(path)
            cleanup.callback(peer.stop)
            log = cleanup.enter_context((peer.path / "daemon.log").open("w"))
            daemon = subprocess.Popen([krabb.with_name("krabb-daemon")], env=envs[i], stdout=log, stderr=log, start_new_session=True)
            cleanup.callback(stop_daemon, daemon)
            wait_ready(krabb, envs[i], daemon)
        if abs(args.clock_seed) >= 1 << 53:
            parser.error("clock seed outside the manifest range")
        bucket = int.from_bytes(hashlib.sha256(args.clock_seed.to_bytes(8, "big", signed=True)).digest()[:8],
                                "big") % 5
        if args.arm=="E" and args.voice_policy:
            parser.error("test the voice variant separately from phase shifts")
        version = "bicameral/0.1-staggered" if args.arm=="E" else "bicameral/0.1-slow"
        if args.voice_policy:
            version="bicameral/0.1-segmented"
        manifest = dict(Version=version,
                        Seed=args.clock_seed, PeriodMS=30000 + 5000*bucket,
                        EpochUnixMS=time.time_ns() // 1_000_000 + 3000,
                        Members=[dict(ID=actor, Key=key) for actor, key in zip(actors, keys)],
                        Edges=edges)
        if args.voice_policy:
            manifest["VoicePolicy"]=args.voice_policy
        for peer, actor in zip(peers, actors):
            peer.call("init", encode(manifest))
            assert peer.call("decision-at", actor, "0") == {"Event": None}
        streams = ([supplied[a] for a in actors] if supplied is not None else
                   [[dict(Label=("east" if i == 0 else "west"), ConfidenceBP=9200)
                     for _ in range(args.beats)] for i in range(len(actors))])
        if args.restart_peer:
            peers[0].stop()
        with concurrent.futures.ProcessPoolExecutor(max_workers=len(actors)) as pool:
            workers = [pool.submit(actor_loop, krabb, envs[i], peers[i].instance, actor,
                                   actors[(i+1) % len(actors)], streams[i], manifest, None, args.arm)
                       for i,actor in enumerate(actors)]
            if args.restart_peer:
                until = manifest["EpochUnixMS"] + manifest["PeriodMS"] - 1500
                while time.time_ns() // 1_000_000 < until:
                    time.sleep(.05)
                peers[0].start(configs[0])
            records = [row for worker in workers for row in worker.result()]
        events = [row["event"] for row in records if "event" in row]
        deadline = time.monotonic() + 15
        shared = {e["ID"]: e for e in events if e["To"]}
        eligible = {identifier: [i for i,actor in enumerate(actors)
                                  if actor in (e["Actor"], e["To"]) or
                                  tuple(sorted((actor,e["Actor"]))) in edges]
                    for identifier,e in shared.items()}
        while True:
            states = [peer.call("state") for peer in peers]
            if all(identifier in states[i]["Events"] for identifier, indices in eligible.items()
                   for i in indices) or time.monotonic() >= deadline:
                break
            time.sleep(.5)
        indexed = {event["ID"]: event for event in events}
        dependencies = []
        for i,state in enumerate(states):
            for identifier in state["Events"]:
                if identifier not in indexed:
                    event = peers[i].call("event", identifier)
                    indexed[identifier] = event
                    dependencies.append(event)
        for event in indexed.values():
            path = root / "verify.json"
            path.write_text(encode(dict(Manifest=manifest, Event=event)))
            subprocess.run(["node", ROOT / "scripts/verify_event.mjs", path],
                           capture_output=True, check=True, timeout=10)
        replay_agrees = all(identifier in states[indices[0]][field] and
                            states[indices[0]][field][identifier] == states[i][field].get(identifier)
                            for identifier, indices in eligible.items() for i in indices
                            for field in ("Voices", "Frames"))
        assert len({(e["Actor"], e["Beat"]) for e in events}) == len(events)
        fingerprints = {name: hashlib.sha256(path.read_bytes()).hexdigest()
                        for name, path in (("peer",ROOT/"bin/bicameral-peer"),
                                           ("plugin",ROOT/"plugin/bin/krabb-plugin-bicameral"))}
        outage_observed = None
        if args.restart_peer:
            outage_observed = (not any(e["Actor"] == actors[0] and e["Beat"] == 0 for e in events)
                               and any(e["Actor"] == actors[1] and e["Beat"] == 0 for e in events)
                               and any(e["Actor"] == actors[0] and e["Beat"] > 0 for e in events))
        print(json.dumps(dict(arm=args.arm, manifest=manifest, outage_observed=outage_observed,
                              inference_usage={a:m.metrics() for a,m in zip(actors,meters)}, rows=records, dependencies=dependencies, binary_sha256=fingerprints, shared_public_events=len(shared),
                              replay_agrees=replay_agrees, signatures_verified=len(indexed),
                              model_decisions=len(events), scheduled=len(records),
                              healthy_target_met=(len(events) >= 38 and all(
                                  sum(e["Actor"] == actor for e in events) >= 18 for actor in actors))
                              if args.beats == 20 and len(actors)==2 else None), indent=2))
        if not replay_agrees or {e["Actor"] for e in events} != set(actors) or outage_observed is False:
            raise SystemExit("Native two-agent smoke gate failed")


if __name__ == "__main__":
    main()
