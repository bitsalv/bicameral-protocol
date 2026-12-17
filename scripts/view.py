"""Generate an offline replay from the paired integration suite."""
from pathlib import Path
import math
import json
import subprocess
import sys

report = json.loads(Path(sys.argv[1]).read_text())


def events(label):
    path = Path("runs", report["prefix"] + label + ".jsonl")
    if label == "alpha-control":
        path = Path("runs/alpha-control.jsonl")
    receipt = json.loads(subprocess.check_output(["bin/lab", "check", path]))
    if receipt != report["runs"][label] or receipt["Status"] != "completed":
        raise ValueError(f"Invalid receipt for {label}")
    records = list(map(json.loads, path.read_text().splitlines()))
    graph = next(r["Data"] for r in records if r["Kind"] == "graph")
    alpha = float(graph["Alpha"])
    priors = [float(a["Prior"]) for a in graph["Agents"]]
    history = [[] for _ in priors]

    def sensitivity(i):
        if not history[i]:
            return priors[i]
        return (1-alpha)*priors[i] + alpha*math.fsum(history[i])/len(history[i])

    result = []
    for r in records:
        if r["Kind"] != "event":
            continue
        e = r["Data"]
        i, j = e["Speaker"], e["Listener"]
        mu = float(graph["Symbols"][str(e["Symbol"])]["Mu"])
        if not math.isclose(sensitivity(i), float(e["Influence"]), rel_tol=1e-12):
            raise ValueError(f"Sensitivity mismatch at {label} step {e['T']}")
        if e["Invented"] and mu != float(e["Influence"]):
            raise ValueError("Invalid inherited metaweight")
        before = sensitivity(j)
        history[i].append(mu)
        history[j].append(mu)
        e["meta"] = [mu, before, sensitivity(j)]
        result.append(e)
    return result


def pair(primary, control):
    x, y = events(primary), events(control)
    if len(x) != 240 or len(y) != 240:
        raise ValueError("Incomplete trajectory")
    rows = []
    for a, b in zip(x, y):
        keys = ("Speaker", "Listener", "Seen", "HeardContext")
        if any(a[k] != b[k] for k in keys):
            raise ValueError("Unpaired exchanges")
        rows.append([*(a[k] for k in keys), a["Symbol"], b["Symbol"],
                     *(float(a[k]) for k in ("Before", "After", "Influence", "Voice")),
                     a["Model"], *a["meta"]])
    return rows


pairs = {}
for row in report["paired"]:
    seed = str(int(row["seed"]))
    pairs[seed] = pair("adaptive"+seed, "fixed"+seed)
if "gemma" in report["runs"]:
    pairs["gemma"] = pair("gemma", "reference")
if len(sys.argv) > 2:
    report["runs"]["alpha-control"] = json.loads(Path(sys.argv[2]).read_text())
    pairs["alpha"] = pair("reference", "alpha-control")
for t, expected in [(12,[2,4,0,0,12]), (29,[4,5,0,0,12,1]),
                    (37,[5,6,0,0,12]), (172,[2,4,0,1,12])]:
    if pairs["12"][t-1][:len(expected)] != expected:
        raise ValueError("Guided story requires the recorded seed 12")
payload = json.dumps(pairs, separators=(",", ":"), allow_nan=False)
print(Path("scripts/view.html").read_text().replace("/*DATA*/{}", payload))
