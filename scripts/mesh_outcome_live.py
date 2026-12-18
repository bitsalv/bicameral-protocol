"""Verify replicated outcome replay on two local processes using mutual TLS."""
import argparse
import contextlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid

from krabb_native_swarm import certificate, loopback_address
from krabb_turn_timing import ROOT


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    group = parser.add_mutually_exclusive_group()
    group.add_argument("--wide", action="store_true")
    group.add_argument("--sources", action="store_true",
                       help="verify distinct outcome attribution over live TLS")
    parser.add_argument("--peer-bin", type=Path, default=ROOT / "bin/bicameral-peer")
    group.add_argument("--clock-fault", action="store_true",
                       help="retransmit a signed record before its receiver has reached that beat")
    group.add_argument("--native-evidence", type=Path,
                       help="retransmit an archived native model outcome without rerunning inference")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="bicameral-outcome-mesh-") as directory, contextlib.ExitStack() as cleanup:
        temp = Path(directory)
        expected = 3750
        if args.native_evidence is not None:
            native = json.loads(args.native_evidence.read_text())
            model_outcome = native["replicated_outcome"]["event"]
            decision = native["signed_fixture"]
            events = [*native["replay_dependencies"], decision["Event"], model_outcome]
            fixture = dict(Manifest=decision["Manifest"],
                           Events=list({event["ID"]: event for event in events}.values()))
            expected = native["replicated_outcome"]["frame"]["VerifiedReliabilityBP"]
            for event in fixture["Events"]:
                envelope = temp / "event.json"
                envelope.write_text(json.dumps(dict(Manifest=fixture["Manifest"], Event=event)))
                subprocess.run(["node", ROOT / "scripts/verify_event.mjs", envelope],
                               check=True, capture_output=True, timeout=10)
        else:
            vectors = temp / "vectors"
            offset = -5500 if args.clock_fault else -230000 if args.sources else -200000
            env = dict(os.environ, BICAMERAL_VECTOR_EPOCH_MS=str(time.time_ns() // 1_000_000 + offset))
            subprocess.run(["node", ROOT / "scripts/protocol_vectors.mjs", vectors], env=env, check=True, timeout=10)
            fixture_name = ("clock-staggered-delayed-event" if args.clock_fault else
                            "wide-proof" if args.wide else "calibration-sources" if args.sources else "calibration")
            fixture = json.loads((vectors / (fixture_name+".json")).read_text())
        addresses = [loopback_address(), loopback_address()]
        actors = ["bruno", "anna"] if args.clock_fault else ["anna", "bruno"]
        nodes = [temp / actor for actor in actors]
        for node in nodes:
            node.mkdir(mode=0o700)
        pins = [certificate(node, actor) for node, actor in zip(nodes, actors)]
        instances = ["outcome-"+uuid.uuid4().hex[:8] for _ in actors]

        def call(i, operation, *args):
            return json.loads(subprocess.check_output(
                [ROOT / "plugin/bin/krabb-plugin-bicameral", "mesh", "at", instances[i],
                 operation, "demo", *args], cwd=nodes[i], text=True, timeout=10))

        for i, node in enumerate(nodes):
            remote = 1 - i
            config = dict(Listen=addresses[i], Mesh="demo", **pins[i][0], LocalActors=[actors[i]], WideProofs=args.wide,
                          Peers=[dict(URL="https://" + addresses[remote], Fingerprint=pins[remote][1],
                                      Actors=[actors[remote]])])
            conf = node / "network.json"
            conf.write_text(json.dumps(config))
            if i == 0 and args.clock_fault:
                (node/"meshes").mkdir(mode=0o700)
                (node/"meshes/demo.json").write_text(json.dumps(fixture))
            log = cleanup.enter_context((node / "network.log").open("w"))
            peer = subprocess.Popen([args.peer_bin.resolve(), "serve", "--network", conf],
                                    cwd=node, env=dict(os.environ, BICAMERAL_INSTANCE=instances[i]),
                                    stdout=subprocess.PIPE, stderr=log, text=True)
            cleanup.callback(stop_peer, peer)
            assert peer.stdout.readline().startswith("ready ")
            if i != 0 or not args.clock_fault:
                call(i, "init", json.dumps(fixture["Manifest"]))
        if args.clock_fault:
            event = fixture["Events"][0]
            args_file = temp/"signed.json"
            args_file.write_text(json.dumps(dict(Manifest=fixture["Manifest"],Event=event)))
            subprocess.run(["node",ROOT/"scripts/verify_event.mjs",args_file],check=True,
                           capture_output=True,timeout=10)
            manifest = fixture["Manifest"]
            opens = manifest["EpochUnixMS"] + manifest["PeriodMS"] // len(manifest["Members"])
            receiver_log = nodes[1]/"network.log"
            while time.time_ns()//1000000 < opens:
                if "future event must wait" in receiver_log.read_text():
                    break
                time.sleep(.025)
            assert "future event must wait" in receiver_log.read_text()
            observed_before = time.time_ns()//1000000
            assert observed_before < opens and not call(1,"ids")
            end = time.monotonic()+10
            while event["ID"] not in call(1,"ids"):
                if time.monotonic() > end:
                    raise TimeoutError("receiver did not import the eligible record")
                time.sleep(.05)
            admitted = time.time_ns()//1000000
            assert admitted >= opens and call(0,"state")==call(1,"state")
            print(json.dumps(dict(signed_event=event["ID"], refused_before_open=True,
                                  admission_delay_ms=admitted-opens, both_replays_match=True,
                                  injection="source snapshot preloaded with independently signed future record"),
                             indent=2))
            return
        events = fixture["Events"]
        for offset in range(0,len(events),64):
            batch=events[offset:offset+64]
            assert call(0, "apply", json.dumps(batch)) == len(batch)
        published = events[-1] if args.wide or args.native_evidence is not None else events[0]
        identifier = published["ID"]
        end = time.monotonic() + 15
        while identifier not in call(1, "ids") and time.monotonic() < end:
            time.sleep(.25)
        a,b = [call(i, "state") for i in (0,1)]
        assert a["Frames"][identifier] == b["Frames"][identifier]
        if args.sources:
            expected_sources = {"anna": {"bruno": dict(ScoreBP=3750, LastOutcomeBeat=2, Evaluations=1),
                                          "carla": dict(ScoreBP=6250, LastOutcomeBeat=4, Evaluations=1)}}
            assert a["SourceReliability"] == b["SourceReliability"] == expected_sources
            assert len(a["Outcomes"]) == len(b["Outcomes"]) == 2
            view = call(0,"agent-view","anna")
            scores = view["SourceReliabilityBP"]
            assert set(scores)=={"bruno","carla"} and scores["bruno"] < 5000 < scores["carla"]
            grant = dict(Actor="anna", Target="bruno", Beat=view["Beat"],
                         RequireJudgment=True,InlineObservation=True,
                         Observation=dict(Label="east",ConfidenceBP=9900))
            call(0,"native-grant","sources-view",json.dumps(grant))
            native_view = call(0,"native-deliberate","sources-view","view-turn","east")
            assert native_view["source_reliability_bp"] == scores
            grant.update(FreezeAuthority=True, Mission="fixture-audit", EvaluatorKey=fixture["Manifest"]["EvaluatorKey"])
            foreign = dict(grant, EvaluatorKey="0"*64)
            rejected = subprocess.run(
                [ROOT / "plugin/bin/krabb-plugin-bicameral", "mesh", "at", instances[0],
                 "native-grant", "demo", "foreign-evaluator", json.dumps(foreign)],
                cwd=nodes[0], text=True, capture_output=True, timeout=10)
            assert rejected.returncode and "evaluator does not match" in rejected.stderr
            call(0,"native-grant","sources-frozen",json.dumps(grant))
            frozen = call(0,"native-deliberate","sources-frozen","view-turn","east")
            assert "source_reliability_bp" not in frozen and frozen["verified_voice_reliability_bp"] == 5000
            print(json.dumps(dict(source_reliability=expected_sources, local_view_reliability_bp=scores,
                                  view_beat=view["Beat"], scoped_native_view_matches=True, frozen_view_hides_feedback=True,
                                  foreign_evaluator_rejected=True,
                                  outcomes_replicated=2, replay_matches=True,
                                  signing="independent Node fixture"), indent=2))
        elif args.wide:
            assert len(a["Events"])==len(b["Events"])==66
            print(json.dumps(dict(profile="segmented", actor_frame=a["Frames"][identifier],
                                  dependencies_replicated=65, events=len(b["Events"]),
                                  independently_replicated=True),indent=2))
        else:
            assert a["Outcomes"] == b["Outcomes"] == {published["Outcome"]["Attestation"]["Action"]:identifier}
            assert a["Frames"][identifier]["VerifiedReliabilityBP"] == expected
            if args.native_evidence is not None:
                print(json.dumps(dict(archived_native_model_event=identifier, proof_records=len(events),
                                      actor_frame=a["Frames"][identifier],
                                      independently_verified=True, independently_replicated=True),indent=2))
            else:
                print(json.dumps(dict(fixture=fixture, actor_frame=a["Frames"][identifier],
                                      independently_replicated=True),indent=2))


def stop_peer(peer):
    peer.terminate()
    peer.wait(timeout=10)
    peer.stdout.close()


if __name__ == "__main__":
    main()
