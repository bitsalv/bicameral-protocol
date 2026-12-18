"""Verify offline quorum provisioning and exercise both live journals."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time

from krabb_turn_timing import ROOT
from mesh_migration_live import emit, peer


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--replay", type=Path, default=ROOT/"bin/protocol-replay")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="bicameral-membership-") as work:
        root = Path(work)
        epoch = time.time_ns() // 1_000_000 - 10000
        subprocess.run(["node", ROOT/"scripts/protocol_vectors.mjs", root/"vectors"],
                       env=dict(os.environ,BICAMERAL_VECTOR_EPOCH_MS=str(epoch)),check=True,timeout=10)
        proof = root/"vectors/membership.json"
        manifests = json.loads(proof.read_text())
        previous, successor = manifests["Previous"], manifests["Successor"]
        current = ROOT/"bin/bicameral-peer"
        for mesh, actor in (("former","dario"), ("next","elena")):
            key_path = root/"mesh-keys"/mesh/(actor+".seed")
            key_path.parent.mkdir(parents=True,mode=0o700)
            fd = os.open(key_path,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600)
            with os.fdopen(fd,"w") as file:
                file.write(hashlib.sha256(f"public-conformance-key:{actor}".encode()).hexdigest()+"\n")
        verified = json.loads(subprocess.check_output([args.replay,"--verify-membership",proof],
                                                      text=True,timeout=5))
        assert verified["Verified"] and verified["Approvals"]==3 and verified["Admissions"]==1
        with peer(current,root) as call:
            assert call("init","former",json.dumps(previous))["Mind"] == verified["PreviousMind"]
            original = emit(call,"former","dario","carla","west")
        with peer(current,root) as call:
            assert call("init","next",json.dumps(successor))["Mind"] == verified["SuccessorMind"]
            assert "unknown actor" in call("view","next","dario",error=True)
            replacement = emit(call,"next","elena","carla","east")
            until = time.monotonic()+10
            while call("view","next","elena")["Beat"] < original["Beat"]:
                if time.monotonic() > until:
                    raise TimeoutError("successor failed to reach previous beat")
                time.sleep(.025)
            rejected = call("apply","next",json.dumps([original]),error=True)
            assert "invalid envelope" in rejected
            assert call("ids","former")==[original["ID"]]
            assert call("ids","next")==[replacement["ID"]]
        for manifest,event in ((previous,original),(successor,replacement)):
            fixture = root/"event.json"
            fixture.write_text(json.dumps(dict(Manifest=manifest,Event=event)))
            subprocess.run(["node",ROOT/"scripts/verify_event.mjs",fixture],check=True,
                           capture_output=True,timeout=5)
        print(json.dumps(dict(proof=verified,removed_actor="dario",admitted_actor="elena",
                              previous_event=original["ID"],successor_event=replacement["ID"],
                              signed_cross_epoch_import_rejected=True, fixtures_verified=True),indent=2))


if __name__=="__main__":
    main()
