"""Integration suite. Run from the project directory with a running supervisor."""
import json
import os
from pathlib import Path
import subprocess
import sys
import time
import uuid

krabb = os.environ.get("KRABB", "krabb")
prefix = uuid.uuid4().hex[:8] + "-"
report = {"prefix": prefix, "runs": {}, "paired": []}


def cli(*args, fail=False):
    p = subprocess.run([krabb, "bicameral", *args], capture_output=True, text=True, timeout=15)
    if fail:
        assert p.returncode != 0, args
        return
    assert p.returncode == 0, p.stderr
    return json.loads(p.stdout) if args[0] != "stop" else None


def run(label, *flags, status="completed"):
    name = prefix + label
    file = Path("runs", name + ".jsonl")
    assert cli("run", name, *flags)["accepted"] == name
    if status == "stopped":
        cli("stop", name)
    deadline = time.monotonic() + 130
    while file.stat().st_mode & 0o200:
        assert time.monotonic() < deadline
        time.sleep(0.05)
    receipt = cli("verify", name)
    assert receipt["Status"] == status, receipt
    report["runs"][label] = receipt
    records = [json.loads(line) for line in file.read_text().splitlines()]
    events = [r["Data"] for r in records if r["Kind"] == "event"]
    assert receipt["Steps"] == len(events)
    return events, records


def compare(x, y):
    assert len(x) == len(y) == 240
    for a, b in zip(x, y):
        assert all(a[k] == b[k] for k in ("Speaker", "Listener", "Seen", "HeardContext", "Invented"))
    return sum(a["Symbol"] != b["Symbol"] for a, b in zip(x, y))


cli("run", prefix+"low", "-calls=1", "-tokens=512", fail=True)
assert not Path("runs", prefix+"low.jsonl").exists()
assert len(run("one", "-steps=1")[0]) == 1
cli("run", prefix+"one", fail=True)
isolated, _ = run("partition","-bridge=false")
groups = {}
for e in isolated:
    group = e["Speaker"] // 6
    assert group == e["Listener"] // 6 == groups.setdefault(e["Symbol"], group)
x, _ = run("reference")
assert x == run("repeat")[0]
if "--model" in sys.argv:
    flags = ["-calls=16", "-tokens=8208"]
    run("stop", *flags, status="stopped")
    y, records = run("gemma", "-calls=6", "-tokens=3078")
    assert sum(e["Model"] for e in y) == 6
    report["hybrid_changes"] = compare(x,y)
    report["model"] = next(r["Data"] for r in records if r["Kind"] == "model")
    report["decisions"] = []
    for r in records:
        if r["Kind"] == "request":
            q = r["Data"]["choice"]
        if r["Kind"] == "response":
            answer = r["Data"]["response"].strip()
            assert y[q["T"]-1]["Symbol"] == q[answer]
            report["decisions"].append(dict(q, answer=answer))
for seed in range(20):
    flag = "-seed="+str(seed)
    a, _ = run("fixed"+str(seed), flag, "-rate=0")
    b, _ = run("adaptive"+str(seed), flag)
    report["paired"].append(dict(seed=seed, changed=compare(a,b)))
print(json.dumps(report,indent=2))
