"""Verify offline key continuity and active peer behavior across two mind IDs."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid

from krabb_turn_timing import ROOT


def fixture_seed(label):
    return hashlib.sha256(label.encode()).hexdigest() + "\n"


def main():
    with tempfile.TemporaryDirectory(prefix="bicameral-rotation-") as directory:
        root = Path(directory)
        vectors = root / "vectors"
        env = dict(os.environ, BICAMERAL_VECTOR_EPOCH_MS=str(time.time_ns() // 1_000_000 - 20000))
        subprocess.run(["node", ROOT / "scripts/protocol_vectors.mjs", vectors],
                       env=env, check=True, timeout=10)
        path = vectors / "rotation.json"
        rotation = json.loads(path.read_text())
        verified = json.loads(subprocess.check_output(
            [ROOT / "bin/protocol-replay", "--verify-rotation", path], timeout=10, text=True))
        assert verified["Verified"] and verified["PreviousMind"] != verified["SuccessorMind"]
        instance = "rotate-" + uuid.uuid4().hex[:8]
        node = root / "peer"
        node.mkdir(mode=0o700)
        proc = subprocess.Popen([ROOT / "bin/bicameral-peer", "serve"], cwd=node,
                                env=dict(os.environ, BICAMERAL_INSTANCE=instance),
                                stdout=subprocess.PIPE, text=True)

        def call(op, mesh, *args, error=None):
            result = subprocess.run([ROOT / "plugin/bin/krabb-plugin-bicameral", "mesh", "at", instance,
                                     op, mesh, *args], cwd=node, text=True, capture_output=True, timeout=10)
            if error is not None:
                assert result.returncode and error in result.stderr, result.stderr
                return None
            result.check_returncode()
            return json.loads(result.stdout)

        def write_seed(mesh, seed):
            key = node / "mesh-keys" / mesh / "anna.seed"
            key.parent.mkdir(mode=0o700,parents=True,exist_ok=True)
            with os.fdopen(os.open(key,os.O_WRONLY|os.O_CREAT|os.O_TRUNC,0o600),"w") as out:
                out.write(seed)

        def signed_record(mesh, error=None):
            view = call("view", mesh, "anna")
            return call("emit", mesh, json.dumps(dict(
                Actor="anna", Kind="decision", To="bruno", Label="east",
                Prev=view["Prev"], Beat=view["Beat"], Cut=view["Cut"])), error=error)

        try:
            assert proc.stdout.readline().startswith("ready ")
            before = call("init","legacy",json.dumps(rotation["Previous"]))
            after = call("init","successor",json.dumps(rotation["Successor"]))
            assert before["Mind"] == verified["PreviousMind"] and after["Mind"] == verified["SuccessorMind"]
            old_key = fixture_seed("public-conformance-key:anna")
            write_seed("legacy",old_key)
            write_seed("successor",old_key)
            original = signed_record("legacy")
            signed_record("successor",error="invalid ID or signature")
            assert not call("ids","successor")
            write_seed("successor",fixture_seed("public-conformance-replacement"))
            replacement = signed_record("successor")
            deadline = time.monotonic() + 10
            while call("view","successor","anna")["Beat"] < original["Beat"]:
                if time.monotonic() >= deadline:
                    raise TimeoutError("successor never reached the old event's numbered beat")
                time.sleep(.05)
            call("apply","successor",json.dumps([original]),error="invalid envelope")
            assert call("ids","legacy")==[original["ID"]]
            assert call("ids","successor")==[replacement["ID"]]
            for manifest,event in [(rotation["Previous"],original),(rotation["Successor"],replacement)]:
                fixture=root/"signed.json"
                fixture.write_text(json.dumps(dict(Manifest=manifest, Event=event)))
                subprocess.run(["node",ROOT/"scripts/verify_event.mjs",fixture],capture_output=True,check=True,timeout=10)
            print(json.dumps(dict(proof=rotation, legacy_record=original, successor_record=replacement,
                                  wrong_key_rejected=True, cross_epoch_replay_rejected=True),indent=2))
        finally:
            proc.terminate()
            proc.wait(timeout=10)
            proc.stdout.close()


if __name__ == "__main__":
    main()
