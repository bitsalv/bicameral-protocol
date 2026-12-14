"""Autonomous local policy clients sharing a seeded Krabb beat."""

from concurrent.futures import ThreadPoolExecutor
import json
import time
import uuid

from mind_live import call


def play(mind, actor, neighbor, label, first, last):
    receipts = []
    known = set()
    for number in range(first, last):
        while True:
            beat = call("beat", mind, actor)
            if beat["Number"] >= number:
                break
            time.sleep(min(0.25, max(0.02, (beat["ClosesUnixMS"] - beat["NowUnixMS"]) / 1000)))
        assert beat["Number"] == number, (actor, number, beat)
        known.update(e["Symbol"] for e in call("hear", mind, actor))
        signals = call("listen", mind, actor)["Signals"]
        dominant = signals[0]["Symbol"]["ID"] if signals else None
        if not known:
            action = ("emit", neighbor, "-", "new:" + label)
        elif dominant in known:
            action = ("emit", neighbor, dominant, dominant)
        else:
            action = ("pass",)
        receipt = call("decide", mind, actor, str(number), f"beat-{number}", *action)
        assert receipt["Beat"] == number
        if receipt["Target"]:
            known.add(receipt["Symbol"])
        receipts.append(receipt)
    return receipts


def main():
    name = "clock-" + uuid.uuid4().hex[:12]
    config = call("create", name, "anna:bruno,bruno:carla,carla:anna", "42")
    other = call("create", name + "-check", "a:b", "42")
    assert config["Clock"]["PeriodMS"] == other["Clock"]["PeriodMS"]
    call("say", name, "anna", "bruno", "new:bypass", "blocked", fail=True)
    first = call("beat", name, "anna")["Number"] + 1
    with ThreadPoolExecutor(max_workers=3) as pool:
        futures = [
            pool.submit(play, name, agent, neighbor, label, first, first + 3)
            for agent, neighbor, label in [
                ("anna", "bruno", "north"),
                ("bruno", "carla", "east"),
                ("carla", "anna", "south"),
            ]
        ]
        receipts = sorted([r for f in futures for r in f.result()], key=lambda r: r["Step"])
    assert len({(e["Actor"], e["Beat"]) for e in receipts}) == 9
    old = receipts[0]
    call("decide", name, old["Actor"], str(old["Beat"]), "late", "pass", fail=True)
    current = call("beat", name, receipts[-1]["Actor"])
    if current["Number"] == receipts[-1]["Beat"]:
        call("decide", name, receipts[-1]["Actor"], str(current["Number"]), "duplicate", "pass", fail=True)
    by_beat = {
        str(n): sorted({e["Symbol"] for e in receipts if e["Beat"] == n and e["Symbol"]})
        for n in range(first, first + 3)
    }
    print(json.dumps(dict(Mind=name, Clock=config["Clock"], Decisions=receipts,
                          SymbolsByBeat=by_beat), indent=2))


if __name__ == "__main__":
    main()
