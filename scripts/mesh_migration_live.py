"""Exercise legacy peer upgrade, rollback and opt-in snapshot isolation."""
import argparse
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid

from krabb_turn_timing import ROOT


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


@contextmanager
def peer(binary, directory, instance=None):
    instance = instance or "migration-" + uuid.uuid4().hex[:8]
    env = dict(os.environ, BICAMERAL_INSTANCE=instance)
    with subprocess.Popen([binary, "serve"], cwd=directory, env=env,
                          stdout=subprocess.PIPE, text=True) as server:
        try:
            if not server.stdout.readline().startswith("ready "):
                raise RuntimeError("peer did not start")

            def call(op, mesh, *args, error=False):
                result = subprocess.run(
                    [ROOT / "plugin/bin/krabb-plugin-bicameral", "mesh", "at", instance,
                     op, mesh, *args], cwd=directory, text=True, capture_output=True, timeout=10)
                if error:
                    if result.returncode == 0:
                        raise AssertionError(f"peer granted unexpected {op} on {mesh}")
                    return result.stderr.strip()
                result.check_returncode()
                return json.loads(result.stdout)

            yield call
        finally:
            server.terminate()
            server.wait(timeout=10)


def emit(call, mesh, actor, neighbor, label, error=False):
    view = call("view", mesh, actor)
    intent = dict(Actor=actor, Kind="decision", To=neighbor, Label=label,
                  Prev=view["Prev"], Beat=view["Beat"], Cut=view["Cut"])
    return call("emit", mesh, json.dumps(intent), error=error)


def exercise(old):
    current = ROOT / "bin/bicameral-peer"
    with tempfile.TemporaryDirectory(prefix="bicameral-version-swap-") as work:
        directory = Path(work)
        keys = directory / "mesh-keys" / "legacy"
        keys.mkdir(parents=True, mode=0o700)
        actors = ["anna", "bruno", "carla"]
        members = [
            dict(ID=actor, Key=subprocess.check_output([old, "keygen", keys / (actor + ".seed")],
                                                        timeout=10, text=True).strip())
            for actor in actors
        ]
        manifest = dict(Version="bicameral/0.1", Seed=42, PeriodMS=4500,
                        EpochUnixMS=time.time_ns() // 1_000_000, Members=members,
                        Edges=[["anna", "bruno"], ["bruno", "carla"]])
        snapshot = directory / "meshes" / "legacy.json"
        pause = directory / "PEER_STOP"
        with peer(old, directory) as call:
            call("init", "legacy", json.dumps(manifest))
            first = emit(call, "legacy", "anna", "bruno", "east")
            prior = call("state", "legacy")

        with peer(current, directory) as call:
            pause.touch()
            current_prior = call("state", "legacy")
            assert all(current_prior[name] == value for name, value in prior.items())
            before = sha(snapshot)
            paused = emit(call, "legacy", "bruno", "carla", "east", error=True)
            assert "paused" in paused and sha(snapshot) == before
            pause.unlink()
            second = emit(call, "legacy", "bruno", "carla", "east")
            opt_in = dict(manifest, Version="bicameral/0.1-segmented", PeriodMS=45000)
            call("init", "isolated", json.dumps(opt_in))

        segmented = directory / "meshes" / "isolated.json"
        segmented_hash = sha(segmented)
        with peer(old, directory) as call:
            assert set(call("ids", "legacy")) == {first["ID"], second["ID"]}
            incompatibility = call("state", "isolated", error=True)
            assert sha(segmented) == segmented_hash
            third = emit(call, "legacy", "carla", "bruno", "west")
        with peer(current, directory) as call:
            assert set(call("ids", "legacy")) == {event["ID"] for event in (first, second, third)}
            call("state", "isolated")

        for event in (first, second, third):
            fixture = directory / "signed.json"
            fixture.write_text(json.dumps(dict(Manifest=manifest, Event=event)))
            subprocess.run(["node", ROOT / "scripts/verify_event.mjs", fixture],
                           capture_output=True, check=True, timeout=10)
        return dict(old_peer_sha256=sha(old), current_peer_sha256=sha(current),
                    legacy_projection_preserved=True, pause_preserved_snapshot=True,
                    independent_signatures=3, legacy_rollback_wrote_event=True,
                    incompatible_snapshot_rejected=True, legacy_rejection=incompatibility,
                    incompatible_snapshot_preserved=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("published_peer", type=Path)
    args = parser.parse_args()
    print(json.dumps(exercise(args.published_peer.resolve()), indent=2))
