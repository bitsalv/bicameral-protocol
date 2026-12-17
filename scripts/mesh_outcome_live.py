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
    parser.add_argument("--wide", action="store_true")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="bicameral-outcome-mesh-") as directory, contextlib.ExitStack() as cleanup:
        temp = Path(directory)
        vectors = temp / "vectors"
        env = dict(os.environ, BICAMERAL_VECTOR_EPOCH_MS=str(time.time_ns() // 1_000_000 - 200000))
        subprocess.run(["node", ROOT / "scripts/protocol_vectors.mjs", vectors], env=env, check=True, timeout=10)
        fixture = json.loads((vectors / ("wide-proof.json" if args.wide else "calibration.json")).read_text())
        addresses = [loopback_address(), loopback_address()]
        actors = ["anna", "bruno"]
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
            log = cleanup.enter_context((node / "network.log").open("w"))
            peer = subprocess.Popen([ROOT / "bin/bicameral-peer", "serve", "--network", conf],
                                    cwd=node, env=dict(os.environ, BICAMERAL_INSTANCE=instances[i]),
                                    stdout=subprocess.PIPE, stderr=log, text=True)
            cleanup.callback(stop_peer, peer)
            assert peer.stdout.readline().startswith("ready ")
            call(i, "init", json.dumps(fixture["Manifest"]))
        events = fixture["Events"]
        for offset in range(0,len(events),64):
            batch=events[offset:offset+64]
            assert call(0, "apply", json.dumps(batch)) == len(batch)
        published = events[-1] if args.wide else events[0]
        identifier = published["ID"]
        end = time.monotonic() + 15
        while identifier not in call(1, "ids") and time.monotonic() < end:
            time.sleep(.25)
        a,b = [call(i, "state") for i in (0,1)]
        assert a["Frames"][identifier] == b["Frames"][identifier]
        if args.wide:
            assert len(a["Events"])==len(b["Events"])==66
            print(json.dumps(dict(profile="segmented", actor_frame=a["Frames"][identifier],
                                  dependencies_replicated=65, events=len(b["Events"]),
                                  independently_replicated=True),indent=2))
        else:
            assert a["Outcomes"] == b["Outcomes"] == {published["Outcome"]["Attestation"]["Action"]:identifier}
            assert a["Frames"][identifier]["VerifiedReliabilityBP"] == 3750
            print(json.dumps(dict(fixture=fixture, actor_frame=a["Frames"][identifier],
                                  independently_replicated=True),indent=2))


def stop_peer(peer):
    peer.terminate()
    peer.wait(timeout=10)
    peer.stdout.close()


if __name__ == "__main__":
    main()
