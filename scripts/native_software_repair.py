"""Run native agents on bounded software repairs and grade approved patches offline."""
import argparse
import hashlib
import json
from pathlib import Path
import random
import subprocess
import sys
import tempfile

from krabb_turn_timing import ROOT
from software_repair_fixture import CASES


def create_observations(seed, cases):
    streams = {actor: [] for actor in ("anna", "bruno")}
    for case in cases:
        for actor, stream in streams.items():
            items = list(case["code"].items())
            order = int.from_bytes(hashlib.sha256(f"{seed}:{actor}:{case['id']}".encode()).digest(), "big")
            random.Random(order).shuffle(items)
            candidates = dict(items)
            stream.append(dict(
                Label="repair", ConfidenceBP=7500, Alternatives=list(candidates),
                Repair=dict(issue=case["id"], requirement=case["requirement"],
                            examples=[case["visible"]], candidates=candidates)))
    return streams


def acceptance(code, checks):
    """Only bundled fixture code reaches the isolated test process."""
    with tempfile.TemporaryDirectory(prefix="bicameral-approved-repair-") as work:
        source = Path(work) / "repair.py"
        source.write_text(code)
        check = """import json, runpy, sys
repair = runpy.run_path(sys.argv[1])["repair"]
checks = json.load(sys.stdin)
print(json.dumps([repair(args) == expected for args,expected in checks]))
"""
        result = subprocess.run([sys.executable, "-I", "-S", "-c", check, source],
                                input=json.dumps(checks), capture_output=True, timeout=5,
                                text=True, check=True, cwd=work)
        return json.loads(result.stdout)


def score(run, cases):
    events = {r["event"]["ID"]: r["event"] for r in run["rows"] if "event" in r}
    events.update({e["ID"]:e for e in run.get("dependencies", [])})
    scores = []
    for row in run["rows"]:
        case = cases[row["beat"]]
        event = row.get("event")
        seen = set()
        while event is not None and event["Learned"]:
            if event["ID"] in seen:
                raise ValueError("signed patch references contain a cycle")
            seen.add(event["ID"])
            event = events[event["Learned"]]
        label = event["Label"] if event is not None else ""
        checks = acceptance(case["code"][label], case["hidden"]) if label in case["code"] else []
        scores.append(dict(actor=row["actor"], beat=row["beat"], issue=case["id"], patch=label,
                           approved=bool(checks), accepted=bool(checks) and all(checks),
                           checks_passed=sum(checks), checks_scheduled=len(case["hidden"])))
    return scores


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--seed", type=int, default=20261217)
    parser.add_argument("--issues", type=int, choices=range(1,len(CASES)+1), default=len(CASES))
    parser.add_argument("--score-existing", action="store_true",
                        help="rerun bundled acceptance checks against an archived trial")
    args = parser.parse_args()
    directory = args.directory.resolve()
    cases = CASES[:args.issues]
    trial = directory/"native-decisions.json"
    if args.score_existing:
        recorded = json.loads((directory/"repair-scores.json").read_text())
        rows = score(json.loads(trial.read_text()), cases)
        if rows != recorded["rows"] or sum(row["accepted"] for row in rows) != recorded["accepted"]:
            raise ValueError("recomputed scores differ from the archive")
        print(json.dumps(recorded, indent=2))
        return
    directory.mkdir(mode=0o700,parents=True,exist_ok=False)
    readings = directory/"observations.json"
    readings.write_text(json.dumps(create_observations(args.seed,cases),indent=2)+"\n")
    with trial.open("x") as output:
        run = subprocess.run([sys.executable, ROOT/"scripts/krabb_native_swarm.py",
                              "--arm","F","--beats",str(len(cases)),"--clock-seed","5",
                              "--observations",readings], cwd=ROOT, timeout=(len(cases)+3)*50,
                             stdout=output)
    scores = score(json.loads(trial.read_text()),cases)
    result = dict(seed=args.seed, gate=run.returncode, scheduled=len(scores),
                  accepted=sum(row["accepted"] for row in scores), rows=scores)
    (directory/"repair-scores.json").write_text(json.dumps(result,indent=2)+"\n")
    print(json.dumps(result,indent=2))
    if run.returncode:
        raise SystemExit(run.returncode)


if __name__ == "__main__":
    main()
