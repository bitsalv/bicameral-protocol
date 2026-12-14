"""Live Krabb check that peers exchange useful proofs and keep distinct logs."""

import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid

from mesh_live import KRABB, ROOT, Peer, encode


def exchange(source, target, actors):
    sent = []
    while True:
        batch = source.call("share", encode(actors), encode(target.call("ids")))
        if batch["Events"]:
            assert target.call("apply", encode(batch["Events"])) == len(batch["Events"])
            sent.extend(e["ID"] for e in batch["Events"])
        if not batch["Remaining"]:
            return sent
        assert batch["Events"]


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
            keys = {actor: peer.key(actor)
                    for peer, actors in [
                        (left, ["anna", "bruno", "emma", "fabio"]),
                        (right, ["carla", "dario", "gina", "hugo"]),
                    ] for actor in actors}
            left.start()
            right.start()
            manifest = dict(Version="bicameral/0.1", Seed=42, PeriodMS=4500,
                            EpochUnixMS=time.time_ns() // 1_000_000,
                            Members=[dict(ID=actor, Key=keys[actor]) for actor in sorted(keys)],
                            Edges=[["anna", "bruno"], ["anna", "carla"], ["carla", "dario"],
                                   ["emma", "fabio"], ["gina", "hugo"]])
            assert left.call("init", encode(manifest)) == right.call("init", encode(manifest))

            local_left = left.call("emit", encode(left.intent("emma", "signal", To="fabio", Label="local-left")))
            local_right = right.call("emit", encode(right.intent("gina", "signal", To="hugo", Label="local-right")))
            direct = left.call("emit", encode(left.intent("anna", "signal", To="bruno", Label="east")))
            assert exchange(left, right, ["carla", "dario", "gina", "hugo"]) == []

            east = left.decide("anna", To="bruno", Learned=direct["ID"])
            toward_right = exchange(left, right, ["carla", "dario", "gina", "hugo"])
            assert toward_right == [direct["ID"], east["ID"]]
            assert right.call("inbox", "carla") == []
            west = right.call("emit", encode(right.intent("dario", "signal", To="carla", Label="west")))
            view = right.call("view", "carla")
            if view["Beat"] <= east["Beat"]:
                time.sleep(max(0, (view["ClosesUnixMS"] - time.time_ns() // 1_000_000) / 1000) + 0.1)
            answer = right.decide("carla", To="anna", Learned=west["ID"])
            toward_left = exchange(right, left, ["anna", "bruno", "emma", "fabio"])
            assert set(toward_left) == {west["ID"], answer["ID"]}
            a, b = [peer.call("state") for peer in (left, right)]
            assert set(a["Events"]) - set(b["Events"]) == {local_left["ID"]}
            assert set(b["Events"]) - set(a["Events"]) == {local_right["ID"]}
            voice = a["Voices"][answer["ID"]]
            assert voice == b["Voices"][answer["ID"]]
            assert voice["Scores"] == [{"Symbol": direct["ID"], "Count": 1}]
            assert exchange(right, left, ["anna", "bruno", "emma", "fabio"]) == []
            print(json.dumps(dict(LeftOnly=[local_left["ID"]], RightOnly=[local_right["ID"]],
                                  Shared=sorted(set(a["Events"]) & set(b["Events"])),
                                  TowardRight=toward_right, TowardLeft=toward_left, Voice=voice),
                             indent=2))
        finally:
            left.stop()
            right.stop()


if __name__ == "__main__":
    main()
