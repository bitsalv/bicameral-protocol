"""Exercise a scoped native decision through a real Krabb daemon and Ollama."""
import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import subprocess
import tempfile
import time
import uuid

from krabb_turn_timing import ROOT, run, stop_daemon, wait_ready
from mesh_live import Peer, encode
from sensor_attestation import attest, make_evaluator


def prepare_host(root, template, krabb, instance=None, control_context=None):
    home = root / "home"
    home.mkdir(mode=0o700)
    for file in ("config.toml", "plugins.lock"):
        shutil.copyfile(template / file, home / file)
    shutil.copytree(template / "plugins", home / "plugins")
    env = dict(os.environ, KRABB_HOME=str(home), KRABB_OLLAMA_HOST="http://127.0.0.1:11434",
               KRABB_OLLAMA_CONTEXT_LENGTH="32768", KRABB_OLLAMA_THINK="false",
               NO_PROXY="127.0.0.1,localhost")
    stage = root / "plugin"
    (stage / "bin").mkdir(parents=True)
    shutil.copyfile(ROOT / "plugin/krabb-plugin.toml", stage / "krabb-plugin.toml")
    launcher = stage / "bin/krabb-plugin-bicameral"
    executable = ROOT / "plugin/bin/krabb-plugin-bicameral"
    trace = root / "trace.ndjson"
    trace.touch(mode=0o600)
    setup = ("export BICAMERAL_NATIVE_INSTANCE=" + instance + "\nexport BICAMERAL_NATIVE_MESH=demo\n"
             if instance else "export BICAMERAL_BENCHMARK_CAPTURE=1\n")
    if control_context:
        setup += "export BICAMERAL_BENCHMARK_CONTEXT=" + shlex.quote(str(control_context)) + "\n"
    launcher.write_text("#!/bin/sh\nexport BICAMERAL_TRACE_FD3=1\n" + setup +
                        "exec " + shlex.quote(str(executable)) + ' "$@" 3>>' +
                        shlex.quote(str(trace)) + "\n")
    launcher.chmod(0o700)
    run(krabb, env, "plugin", "install", "bicameral", "--source", stage, "--yes")
    return home, env, trace


def main():
    krabb = Path(os.environ["KRABB"]).resolve()
    template = Path(os.environ["KRABB_HOME"]).resolve()
    with tempfile.TemporaryDirectory(prefix="bicameral-commit-") as directory:
        root = Path(directory)
        instance = "commit-" + uuid.uuid4().hex[:8]
        home, env, trace = prepare_host(root, template, krabb, instance)
        peer = Peer(root / "peer", instance, home)
        with (root / "daemon.log").open("w") as log:
            daemon = subprocess.Popen([krabb.with_name("krabb-daemon")], env=env,
                                      stdout=log, stderr=log, start_new_session=True)
            try:
                wait_ready(krabb, env, daemon)
                keys = [dict(ID=actor, Key=peer.key(actor)) for actor in ("anna", "bruno")]
                peer.start()
                replicated = os.getenv("BICAMERAL_TEST_REPLICATED_OUTCOME") == "1"
                verification = replicated or os.getenv("BICAMERAL_TEST_VERIFICATION") == "1"
                evaluator_key = make_evaluator(root / "sensor.key") if verification else ""
                judgment = verification or os.getenv("BICAMERAL_TEST_JUDGMENT") == "1"
                seed = next(value for value in range(100)
                            if int.from_bytes(hashlib.sha256(value.to_bytes(8, "big")).digest()[:8],
                                              "big") % 5 == 4) if judgment else 42
                period = 50000 if judgment else 45000
                epoch = time.time_ns() // 1_000_000 - (period - 8000 if judgment else 0)
                manifest = dict(Version="bicameral/0.1-segmented" if replicated else "bicameral/0.1-slow", Seed=seed, PeriodMS=period,
                                EpochUnixMS=epoch, Members=keys, Edges=[["anna", "bruno"]])
                if replicated:
                    manifest["EvaluatorKey"]=evaluator_key
                peer.call("init", encode(manifest))
                dependencies = []
                if judgment:
                    own = peer.call("emit", encode(peer.intent("anna", "signal", To="bruno", Label="east")))
                    voice = peer.decide("bruno", To="anna", Label="west")
                    assert own["Beat"] == voice["Beat"] == 0
                    dependencies.extend((own, voice))
                    while time.time_ns() // 1_000_000 < epoch + period:
                        time.sleep(.05)
                beat = int(judgment)
                name = "decision-" + uuid.uuid4().hex[:8]
                session = "tui-" + name
                grant = encode(dict(Actor="anna", Target="bruno", Beat=beat, RequireJudgment=judgment,
                                    Mission="sensor-audit" if verification else "", EvaluatorKey=evaluator_key,
                                    Observation=dict(Label="east", ConfidenceBP=9900)))
                peer.call("native-grant", session, grant)
                peer.call("native-listen", "tui-foreign", "foreign", error="unauthorized")
                started = time.monotonic()
                started_wall = time.time_ns()
                signal_requested = os.getenv("BICAMERAL_TEST_SIGNAL") == "1"
                prompt = ("Call bicameral_observe, then use bicameral_judge to record your own "
                          "assessment based on that private observation before you listen. "
                          "Then call bicameral_listen. " if judgment else "Call bicameral_listen first. ")
                if verification:
                    prompt += ("When listen returns a verification_task, call bicameral_verify "
                               "with its task ID and the view ID before committing a decision. ")
                prompt += ("Choose an available option and call bicameral_decide exactly once "
                           "with the view token and choice. ")
                if signal_requested:
                    prompt += "After deciding, call bicameral_signal once with empty arguments. "
                reply = run(krabb, env, "tui", "--session", name, "--once", prompt +
                            "Report the decision event ID.")
                duration = time.monotonic() - started
                timings = [json.loads(line) for line in trace.read_text().splitlines()]
                commit = next(t for t in timings if t.get("method") == "bicameral_decide")
                listen = next(t for t in timings if t.get("method") == "bicameral_listen")
                receipt_seconds = (commit["result_ready_unix_ns"] - started_wall) / 1e9
                assert 0 < receipt_seconds <= duration
                sessions = [json.loads(p.read_text()) for p in (home / "data/sessions/records").glob("*.json")]
                record = next(s for s in sessions if s["id"] == session)
                messages = record["messages"]
                results = {m["sender"]: m["content"] for m in messages if m["role"] == "tool"}
                assert set(results) >= {"bicameral_listen", "bicameral_decide"}, messages
                decision = json.loads(results["bicameral_decide"][0]["text"])
                event = peer.call("event", decision["event"])
                assert event["Actor"] == "anna" and event["Beat"] == beat
                signal = None
                if signal_requested:
                    receipt = json.loads(results["bicameral_signal"][0]["text"])
                    signal = peer.call("event", receipt["event"])
                    assert signal["Kind"] == "signal" and signal["Prev"] == event["ID"]
                    assert signal["Beat"] == beat and not signal["Cut"]
                latest = peer.call("ids")
                expected = {event["ID"], *(e["ID"] for e in dependencies)}
                if signal is not None:
                    expected.add(signal["ID"])
                assert set(latest) == expected, latest
                state = json.loads(next((peer.path / "meshes/native").glob("*.json")).read_text())
                frame = peer.call("state")["Frames"][event["ID"]]
                verification_receipt = None
                if verification:
                    staged = json.loads(results["bicameral_verify"][0]["text"])
                    task = peer.call("native-task", session)
                    assert task["task"]["ID"] == staged["staged"] and task["outcome"] is None
                    statement = attest(root / "sensor.key", task["action"], dict(Label="west", ConfidenceBP=9900))
                    fresh = encode(statement)
                    altered_outcome = encode(dict(statement, Label="east"))
                    peer.call("native-outcome", session, task["action"], altered_outcome, error="signature")
                    result = peer.call("native-outcome", session, task["action"], fresh)
                    assert result == peer.call("native-outcome", session, task["action"], fresh)
                    verification_receipt = dict(task=task["task"], outcome=result, evaluator_key=evaluator_key)

                if judgment:
                    order = [m["sender"] for m in messages if m["role"] == "tool"]
                    assert order.index("bicameral_observe") < order.index("bicameral_judge") < order.index("bicameral_listen") < order.index("bicameral_decide"), order
                    if state["Choice"] != "C" and state["Judgment"] == "east":
                        assert event["Meta"]["Proposal"] == own["ID"] and frame["DissonanceBP"] == 3000
                    if state["Choice"] == "C":
                        assert not event["Meta"]["Proposal"] and frame["DissonanceBP"] == 0
                peer.stop()
                peer.start()
                args = (session, state["Turn"], state["ViewID"], state["Choice"])
                peer.call("native-decide", session, "foreign-turn", *args[2:], error="unauthorized")
                other = "A" if state["Choice"] != "A" else "C"
                peer.call("native-decide", *args[:3], other, error="conflicting")
                retry = peer.call("native-decide", *args)
                assert retry["event"] == event["ID"] and retry["existing"]
                if signal is not None:
                    retried_signal = peer.call("native-signal", session, state["Turn"])
                    assert retried_signal["event"] == signal["ID"] and retried_signal["existing"]
                assert peer.call("ids") == latest
                fixture = dict(Manifest=manifest, Event=event)
                fixture_path = root / "signed.json"
                fixture_path.write_text(encode(fixture))
                subprocess.run(["node", ROOT / "scripts/verify_event.mjs", fixture_path],
                               capture_output=True, check=True, timeout=10)
                altered = dict(event, Signature=("0" if event["Signature"][0] != "0" else "1")
                               + event["Signature"][1:])
                fixture_path.write_text(encode(dict(Manifest=manifest, Event=altered)))
                tampered = subprocess.run(["node", ROOT / "scripts/verify_event.mjs", fixture_path],
                                          capture_output=True, timeout=10)
                assert tampered.returncode != 0
                replicated_outcome = None
                if replicated:
                    while time.time_ns() // 1_000_000 < epoch + period * 2:
                        time.sleep(.05)
                    following = "followup-" + uuid.uuid4().hex[:8]
                    peer.call("native-grant", "tui-"+following, encode(dict(
                        Actor="anna", Target="bruno", Beat=2, RequireJudgment=True,
                        Mission="sensor-audit", EvaluatorKey=evaluator_key,
                        Observation=dict(Label="west", ConfidenceBP=9900))))
                    run(krabb, env, "tui", "--session", following, "--once",
                        "Call bicameral_observe to read the private observation and previous "
                        "verification. Call bicameral_judge before bicameral_listen, "
                        "then call bicameral_decide with the view token and your choice.")
                    followup = peer.call("decision-at", "anna", "2")["Event"]
                    assert followup is not None and followup["Outcome"]["Decision"] == event["ID"]
                    final_frame = peer.call("state")["Frames"][followup["ID"]]
                    assert final_frame["VerifiedReliabilityBP"] > 5000
                    replay_path=root / "replay.json"
                    replay_path.write_text(encode(dict(Manifest=manifest,Events=dependencies+[event,followup])))
                    subprocess.run([ROOT/"bin/protocol-replay",replay_path],capture_output=True,check=True,timeout=10)
                    replicated_outcome=dict(event=followup,frame=final_frame)
                print(json.dumps(dict(tool_dispatch_verified=True, signed_fixture=fixture,
                                      conversation_seconds=duration, receipt_seconds=receipt_seconds,
                                      listen_seconds=(listen["result_ready_unix_ns"] - started_wall) / 1e9,
                                      peer_commit_round_trip_seconds=(commit["result_ready_unix_ns"] -
                                                                      commit["received_unix_ns"]) / 1e9,
                                      reply_mentions_id=event["ID"] in reply,
                                      retry_after_peer_restart=True, changed_choice_rejected=True,
                                      foreign_context_rejected=True, choice=state["Choice"],
                                      signature_verified=True, signature_mutation_rejected=True,
                                      private_judgment=state.get("Judgment") if judgment else None,
                                      voice_label=state.get("VoiceLabel"), frame=frame,
                                      replay_dependencies=dependencies, post_decision_signal=signal,
                                      verification_receipt=verification_receipt, replicated_outcome=replicated_outcome), indent=2))
            finally:
                peer.stop()
                stop_daemon(daemon)


if __name__ == "__main__":
    main()
