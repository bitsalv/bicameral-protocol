"""Pair alpha=0 and alpha=1 on verified Krabb run logs.

Generate the alpha=0 arm with --collect and a running supervisor UDS.
Use --start/--end (inclusive/exclusive) to select recorded alpha=1 seeds.
"""
import argparse
import collections
import csv
import json
import math
import os
from pathlib import Path
import subprocess
import time

CASES = ("before", "after")
METHODS = ("receiver", "symbol")


def cli(*args):
    program = os.environ.get("KRABB", "krabb")
    raw = subprocess.check_output([program, "bicameral", *args], timeout=10)
    return json.loads(raw)


def collect(run_id, seed):
    cli("run", run_id, f"-seed={seed}", "-alpha=0", "-rate=0.4", "-gamma=0")
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline:
        status = cli("status", run_id)
        if status["Status"] == "completed":
            return
        if status["Status"] != "running":
            raise ValueError(status)
        time.sleep(0.1)
    raise TimeoutError(run_id)


def events(run_id, seed, alpha):
    path = Path("runs", run_id + ".jsonl")
    status = json.loads(subprocess.check_output(["bin/lab", "check", path], timeout=10))
    if status["Status"] != "completed" or status["Steps"] != 240 or status["Calls"]:
        raise ValueError(f"{run_id} is not a complete numerical run")
    records = [json.loads(line) for line in path.read_text().splitlines()]
    config = records[0]["Data"]["config"]
    expected = dict(Seed=seed, Alpha=alpha, Gamma=0, Rate=0.4, Bridge=True)
    if any(config[key] != value for key, value in expected.items()):
        raise ValueError(f"Unexpected configuration in {run_id}")
    return status["Head"], [r["Data"] for r in records if r["Kind"] == "event"]


def measure(rows):
    # External online decoder. True labels from past exchanges train both decoders.
    # The receiver's own observation and identity are available to both.
    context = collections.defaultdict(collections.Counter)
    symbols = collections.defaultdict(collections.Counter)
    counts = collections.Counter()
    loss = collections.Counter()
    correct = collections.Counter()
    for e in rows:
        phase = "before" if e["T"] <= 120 else "after"
        y = e["Seen"]
        key = (e["Listener"], e["HeardContext"])
        symbol_key = (*key, e["Symbol"])
        seen = context[key]
        token = symbols[symbol_key]
        base = (seen[1] + 0.5) / (sum(seen.values()) + 1)
        with_symbol = (token[1] + 4 * base) / (sum(token.values()) + 4)
        counts[phase, y] += 1
        for method, p in zip(METHODS, (base, with_symbol)):
            loss[method, phase] -= math.log2(p if y else 1 - p)
            correct[method, phase, y] += 0.5 if p == 0.5 else int((p > 0.5) == y)
        seen[y] += 1
        token[y] += 1
    result = {}
    for phase in CASES:
        for method in METHODS:
            result[f"{phase}_{method}_bits"] = loss[method, phase] / sum(counts[phase, y] for y in (0, 1))
            result[f"{phase}_{method}_balanced"] = sum(
                correct[method, phase, y] / counts[phase, y] for y in (0, 1)
            ) / 2
        result[f"{phase}_symbol_gain"] = result[f"{phase}_receiver_bits"] - result[f"{phase}_symbol_bits"]
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--collect", action="store_true")
    parser.add_argument("--start", type=int, default=0)
    parser.add_argument("--end", type=int, default=20)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    suite = json.loads(Path("evidence/v03.json").read_text())
    out = []
    for seed in range(args.start, args.end):
        ids = (f"metaweights-alpha0-{seed}", f"{suite['prefix']}adaptive{seed}")
        if args.collect and not Path("runs", ids[0] + ".jsonl").exists():
            collect(ids[0], seed)
        (head0, a), (head1, b) = [events(run_id, seed, arm) for arm, run_id in enumerate(ids)]
        keys = ("T", "Speaker", "Listener", "Seen", "HeardContext")
        if len(a) != len(b) or any(
            x[k] != z[k] for x, z in zip(a, b) for k in keys
        ):
            raise ValueError(f"Unpaired seed {seed}")
        row = dict(seed=seed, alpha0=ids[0], alpha1=ids[1], head0=head0, head1=head1,
                   changed=sum(x["Symbol"] != z["Symbol"] for x, z in zip(a, b)))
        for arm, rows in enumerate((a, b)):
            row.update({f"a{arm}_{k}": v for k, v in measure(rows).items()})
        out.append(row)
    if not out:
        parser.error("Choose at least one seed")
    with args.output.open("w", newline="") as file:
        writer = csv.DictWriter(file, fieldnames=list(out[0]))
        writer.writeheader()
        writer.writerows(out)


if __name__ == "__main__":
    main()
