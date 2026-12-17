"""Run autonomous closed-loop agents against a changing task on two Alpine peers."""

import json
from pathlib import Path
import subprocess
import tempfile
import time

from docker_mesh import Demo, ROOT, compact

TRUTH = ["east", "east", "west", "west", "west"]
SENSORS = {
    "anna": [("east", 8500), ("east", 8500), ("west", 8500), ("west", 8500), ("west", 8500)],
    "carla": [("east", 8500), ("west", 5100), ("east", 5100), ("west", 8500), ("west", 8500)],
}


def start(demo, peer, actor):
    return subprocess.Popen(
        ["docker", "compose", "-p", demo.project, "exec", "-T", peer,
         "bicameral-agent", "/conf/" + actor + ".json"],
        cwd=ROOT, env=demo.env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
    )


def experiment(demo):
    demo.compose("build", "left", timeout=240)
    keys = demo.configure()
    first = 2
    for peer, actor, neighbor in [("left", "anna", "carla"), ("right", "carla", "anna")]:
        config = dict(Actor=actor, Target=neighbor, Mesh="demo", StartBeat=first,
                      Observations=[dict(Label=label, ConfidenceBP=confidence)
                                    for label, confidence in SENSORS[actor]])
        (demo.path / peer / "conf" / (actor + ".json")).write_text(json.dumps(config))
    demo.compose("up", "-d", "--no-build", timeout=60)
    manifest = dict(Version="bicameral/0.1", Seed=42, PeriodMS=4500,
                    EpochUnixMS=time.time_ns() // 1_000_000,
                    Members=[dict(ID=actor, Key=keys[actor]) for actor in sorted(keys)],
                    Edges=[["anna", "carla"]])
    for peer in ("left", "right"):
        demo.wait(lambda: demo.cli(peer, "init", compact(manifest)))

    clients = [start(demo, peer, actor) for peer, actor in [("left", "anna"), ("right", "carla")]]
    records = []
    try:
        # Both processes have their full task inputs. The harness does not choose
        # any symbol or trigger individual decisions after launching them.
        for client in clients:
            out, err = client.communicate(timeout=50)
            assert client.returncode == 0, err
            records.extend(json.loads(line) for line in out.splitlines())
    finally:
        for client in clients:
            if client.poll() is None:
                client.terminate()
                client.wait(timeout=10)

    expected = len(TRUTH) * len(SENSORS)
    assert len(records) == expected
    assert len({(r["Actor"], r["Beat"]) for r in records}) == expected
    assert all(r["Event"] for r in records), records
    expected_events = {r["Event"] for r in records}
    demo.wait(lambda: all(expected_events.issubset(demo.cli(peer, "ids")) for peer in ("left", "right")))
    left, right = [demo.cli(peer, "state") for peer in ("left", "right")]
    for event in expected_events:
        assert left["Voices"][event] == right["Voices"][event]
        assert left["Frames"][event] == right["Frames"][event]
    assert any(left["Voices"][eid]["Scores"] for eid in expected_events)
    hits = sum(r["Output"] == TRUTH[r["Beat"] - first] for r in records)
    local_baseline = sum(label == truth for sensors in SENSORS.values()
                         for (label, _), truth in zip(sensors, TRUTH))
    return dict(Agents=sorted(SENSORS), Decisions=len(records), Matched=hits,
                ObservationBaseline=local_baseline, Truth=TRUTH, StartBeat=first,
                VoiceChoices=sum(r["Reason"] == "collective-voice" for r in records),
                PeersAgreeOnSignedReplay=True,
                Turns=sorted(records, key=lambda row: (row["Beat"], row["Actor"])))


def main():
    scratch = ROOT / ".docker-runtime"
    scratch.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=scratch) as temp:
        demo = Demo(Path(temp))
        try:
            print(json.dumps(experiment(demo), indent=2))
        finally:
            demo.compose("down", "--volumes", "--remove-orphans", timeout=45)


if __name__ == "__main__":
    main()
