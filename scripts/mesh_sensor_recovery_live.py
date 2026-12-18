"""Recover a signed local sensor ticket after submission fails across a peer restart."""
import argparse
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import uuid

from krabb_turn_timing import ROOT
from mesh_migration_live import emit, peer
from sensor_attestation import make_evaluator


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--checkpoint-replay", type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="bicameral-sensor-restart-") as work:
        root = Path(work)
        node = root / "node"
        node.mkdir()
        mesh, session = "demo", "sensor-recovery"
        instance = "sensor-" + uuid.uuid4().hex[:8]
        current = ROOT / "bin/bicameral-peer"
        keys = node / "mesh-keys" / mesh
        keys.mkdir(parents=True, mode=0o700)
        members = [dict(ID=actor, Key=subprocess.check_output(
            [current, "keygen", keys / (actor + ".seed")], text=True, timeout=10).strip())
            for actor in ("anna", "bruno")]
        evaluator = root / "evaluator.pem"
        public_key = make_evaluator(evaluator)
        manifest = dict(Version="bicameral/0.1-segmented", Seed=5, PeriodMS=50000,
                        EpochUnixMS=time.time_ns() // 1_000_000 - 48000, Members=members,
                        Edges=[["anna","bruno"]], EvaluatorKey=public_key)
        journal = root / "slots.ndjson"
        readings = root / "readings.json"
        readings.write_text(json.dumps({"1":dict(Label="west",ConfidenceBP=9900)}))
        receipts = root / "receipts"
        command = [sys.executable, ROOT / "scripts/local_sensor_executor.py",
                   "--journal", journal, "--sensor", readings, "--receipts", receipts,
                   "--evaluator-key", evaluator, "--instance", instance, "--mesh", mesh,
                   "--slots", "2", "--timeout", "8"]
        pause = node / "PEER_STOP"
        with peer(current, node, instance) as call:
            call("init", mesh, json.dumps(manifest))
            first = emit(call, mesh, "bruno", "anna", "west")
            assert first["Beat"] == 0
            while time.time_ns() // 1_000_000 < manifest["EpochUnixMS"] + manifest["PeriodMS"]:
                time.sleep(.025)
            grant = dict(Actor="anna", Target="bruno", Beat=1, Observation=dict(Label="east",ConfidenceBP=9300),
                         RequireJudgment=True, InlineObservation=True, Mission="fixture-audit",
                         EvaluatorKey=public_key)
            call("native-grant", mesh, session, json.dumps(grant))
            view = call("native-deliberate", mesh, session, "turn", "east")
            task = view["verification_task"]["ID"]
            call("native-verify", mesh, session, "turn", view["view"], task)
            call("native-decide", mesh, session, "turn", view["view"], "A")
            dispatch = call("native-task", mesh, session)
            assert dispatch["outcome"] is None
            journal.write_text('{"actor":"anna","beat":0,"disposition":"no-observation"}\n'
                               '{"actor":"anna","beat":1,"disposition":"published","session":"sensor-recovery"}\n')
            pause.touch()
            paused = subprocess.run(command, cwd=ROOT, capture_output=True, text=True, timeout=15)
            assert paused.returncode != 0 and not paused.stdout
            assert call("native-task", mesh, session)["outcome"] is None
            tickets = list(receipts.glob("*.json"))
            assert len(tickets)==1
            original = tickets[0].read_bytes()
        pause.unlink()
        archive = node / "meshes" / (mesh + ".json")
        checkpoint_file = root / "trusted-checkpoint.json"
        if args.checkpoint_replay:
            verify = [args.checkpoint_replay, "--verify-checkpoint", archive, checkpoint_file]
            create = [args.checkpoint_replay, "--create-checkpoint", archive]
            pending_checkpoint = subprocess.check_output(create, text=True, timeout=15)
            checkpoint_file.write_text(pending_checkpoint)
            assert json.loads(subprocess.check_output(verify, text=True, timeout=15))["Verified"]
        with peer(current, node, instance) as call:
            result = subprocess.check_output(command, cwd=ROOT, text=True, timeout=15)
            replayed = call("native-task", mesh, session)["outcome"]
            assert replayed["Attestation"] == json.loads(original)
            assert json.loads(result) == replayed
            assert tickets[0].read_bytes() == original
            assert subprocess.check_output(command, cwd=ROOT, text=True, timeout=15) == ""
            assert call("native-task", mesh, session)["outcome"] == replayed
        report = dict(action=dispatch["action"], missing_observation_slot_handled=True,
                      paused_submission_rejected=True, peer_restarted=True,
                      same_signed_ticket_reused=True, repeat_emitted_no_outcome=True,
                      outcome=replayed)
        if args.checkpoint_replay:
            changed = subprocess.run(verify, capture_output=True, text=True, timeout=15)
            assert changed.returncode and "checkpoint mismatch" in changed.stderr
            anchor = subprocess.check_output(create, text=True, timeout=15)
            checkpoint_file.write_text(anchor)
            assert json.loads(subprocess.check_output(verify, text=True, timeout=15))["Verified"]
            receipt = next((archive.parent / "native").glob("*.json"))
            receipt.rename(receipt.with_suffix(".offline"))
            rejected = subprocess.run(verify, capture_output=True, text=True, timeout=15)
            assert rejected.returncode and "checkpoint mismatch" in rejected.stderr
            report["checkpoint"] = dict(verified=json.loads(anchor), pending_grant_verified=True,
                                        subsequent_outcome_changes_checkpoint=True, missing_grant_rejected=True)
        print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()
