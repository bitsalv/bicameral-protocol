"""Live Krabb test of signed exchange between independently stored supervisors."""

import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid


ROOT = Path.cwd()
KRABB = os.environ.get("KRABB", "krabb")


def encode(value):
    return json.dumps(value, separators=(",", ":"))


class Peer:
    def __init__(self, path, instance, home):
        self.path = path
        self.instance = instance
        self.env = dict(os.environ, KRABB_HOME=str(home), BICAMERAL_INSTANCE=instance)
        path.mkdir()
        (path / "plugin").symlink_to(ROOT / "plugin")
        self.process = None

    def start(self, network=None):
        command = [ROOT / "bin/bicameral-peer", "serve"]
        if network is not None:
            command.extend(["--network", network])
        self.process = subprocess.Popen(
            command, cwd=self.path, env=self.env,
            stdout=subprocess.PIPE, text=True,
        )
        line = self.process.stdout.readline()
        assert line.startswith("ready "), line

    def stop(self):
        if self.process is not None:
            if self.process.poll() is None:
                self.process.terminate()
            self.process.wait(timeout=10)
            self.process.stdout.close()
            self.process = None

    def key(self, actor):
        path = self.path / "mesh-keys/demo" / (actor + ".seed")
        path.parent.mkdir(parents=True, exist_ok=True)
        return subprocess.check_output(
            [ROOT / "bin/bicameral-peer", "keygen", path], text=True, timeout=10,
        ).strip()

    def call(self, operation, *args, error=None):
        p = subprocess.run(
            [KRABB, "bicameral", "mesh", "at", self.instance, operation, "demo", *args],
            env=self.env, cwd=self.path, capture_output=True, text=True, timeout=10,
        )
        if error is not None:
            assert p.returncode and error.lower() in p.stderr.lower(), (p.returncode, p.stderr)
            return
        assert p.returncode == 0, (operation, p.stderr)
        return json.loads(p.stdout)

    def intent(self, actor, kind, **kwargs):
        view = self.call("view", actor)
        return dict(Actor=actor, Kind=kind, Prev=view["Prev"], Beat=view["Beat"],
                    Cut=view["Cut"] if kind == "decision" else [], **kwargs)

    def decide(self, actor, **kwargs):
        for _ in range(5):
            intent = self.intent(actor, "decision", **kwargs)
            try:
                return self.call("emit", encode(intent))
            except AssertionError as error:
                if "beat closed or already decided" not in str(error).lower():
                    raise
        raise AssertionError("Unable to submit a decision during an open beat")


def main():
    with tempfile.TemporaryDirectory() as temp:
        base = Path(temp)
        home = base / "krabb-home"
        subprocess.run(
            [KRABB, "plugin", "install", "bicameral", "--source", ROOT / "plugin", "--yes"],
            env=dict(os.environ, KRABB_HOME=str(home)), check=True, stdout=subprocess.DEVNULL,
            timeout=10,
        )
        suffix = uuid.uuid4().hex[:8]
        left, right = [Peer(base / side, side + "-" + suffix, home) for side in ("left", "right")]
        try:
            keys = {"anna": left.key("anna"), "bruno": left.key("bruno"),
                    "carla": right.key("carla"), "dario": right.key("dario")}
            left.start()
            right.start()
            manifest = dict(Version="bicameral/0.1", Seed=42, PeriodMS=4500,
                            EpochUnixMS=time.time_ns() // 1_000_000,
                            Members=[dict(ID=actor, Key=key) for actor, key in keys.items()],
                            Edges=[["anna", "bruno"], ["anna", "carla"], ["carla", "dario"]])
            assert left.call("init", encode(manifest)) == right.call("init", encode(manifest))

            direct_intent = left.intent("anna", "signal", To="bruno", Label="east")
            direct = left.call("emit", encode(direct_intent))
            left.call("emit", encode(direct_intent), error="stale actor head")
            assert left.call("state")["Inboxes"]["bruno"] == [direct["ID"]]
            assert left.call("view", "carla")["Voice"]["Scores"] == []
            right.call("emit", encode(right.intent("anna", "signal", To="bruno", Label="east")),
                       error="no local signing key")

            east = left.decide("anna", To="bruno", Learned=direct["ID"])
            before = right.decide("carla")
            west = right.decide("dario", To="carla", Label="west")
            assert left.call("state")["Events"] != right.call("state")["Events"]
            # Only require a duplicate rejection if the tested beat is still open.
            duplicate = left.intent("anna", "decision")
            duplicate["Beat"] = east["Beat"]
            left.call("emit", encode(duplicate), error="already decided")

            # Omit the prerequisite first, then deliver an atomic batch in reverse order.
            right.call("apply", encode([east]), error="missing dependency")
            assert len(right.call("state")["Events"]) == 2
            assert right.call("apply", encode([east, direct, east])) == 2
            assert left.call("apply", encode([west, before])) == 2
            assert right.call("apply", encode([direct])) == 0
            shared = right.call("state")
            assert shared == left.call("state")
            assert shared["Inboxes"]["carla"] == [west["ID"]]
            assert shared["Voices"][before["ID"]]["Scores"] == []

            latch = left.path / "PEER_STOP"
            latch.touch()
            left.call("apply", encode([west]), error="local replica paused")
            assert shared == left.call("state")
            left.stop()
            close_ms = right.call("view", "carla")["ClosesUnixMS"]
            time.sleep(max(0, (close_ms - time.time_ns() // 1_000_000) / 1000) + 0.1)
            after = right.decide("carla")
            assert left.process is None
            latch.unlink()
            left.start()
            assert shared == left.call("state")
            assert left.call("apply", encode([after])) == 1
            final = left.call("state")
            assert final == right.call("state")
            assert final["Voices"][before["ID"]] == shared["Voices"][before["ID"]]
            assert {x["Symbol"] for x in final["Voices"][after["ID"]]["Scores"]} == {direct["ID"], west["ID"]}
            result = dict(ManifestsEqual=True, IndependentStates=True, RestartVerified=True,
                          DecisionWhileOtherPeerOffline=True, LabNotStarted=True,
                          Direct=direct["ID"], East=east["ID"], West=west["ID"], Before=before["ID"],
                          After=after["ID"], HistoricalVoice=final["Voices"][before["ID"]],
                          LaterVoice=final["Voices"][after["ID"]], MergedEvents=len(final["Events"]))
            print(json.dumps(result, indent=2))
        finally:
            left.stop()
            right.stop()


if __name__ == "__main__":
    main()
