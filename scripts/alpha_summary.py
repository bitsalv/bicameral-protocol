"""Summarize paired effects with an exploratory bootstrap by seed."""
import csv
import json
import random
import statistics
import sys


def estimate(values):
    rng = random.Random(42)
    boot = sorted(statistics.mean(rng.choices(values, k=len(values))) for _ in range(10000))
    return dict(mean=statistics.mean(values), lo=boot[250], hi=boot[9749],
                positive=sum(x > 0 for x in values))


with open(sys.argv[1]) as file:
    rows = list(csv.DictReader(file))
changes = [int(r["changed"]) for r in rows]
print(json.dumps(dict(
    seeds=len(rows), choices=sum(changes), median=statistics.median(changes),
    minimum=min(changes), maximum=max(changes),
    by_phase={
        phase: {metric: estimate([float(r[f"a1_{phase}_{metric}"]) -
                                  float(r[f"a0_{phase}_{metric}"]) for r in rows])
                for metric in ("symbol_gain", "symbol_bits", "symbol_balanced")}
        for phase in ("before", "after")
    }), indent=2))
