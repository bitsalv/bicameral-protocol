"""Compare retained verified feedback with a reset on two new repair issues."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile

from krabb_turn_timing import ROOT
from native_software_repair import create_observations, score
from run_paired_pilot import model_digest
from sensor_attestation import attest, make_evaluator
from software_repair_fixture import CASES

TRANSFER = (
    {
        "id": "address-list",
        "requirement": "Trim and lowercase each address, then keep the first instance of each nonempty result.",
        "code": {
            "address-a": "def repair(items):\n    return [v.strip().lower() for v in dict.fromkeys(items) if v.strip()]\n",
            "address-b": "def repair(items):\n    return list(dict.fromkeys(v.strip().lower() for v in items if v.strip()))\n",
        },
        "visible": ["A@x", "B@x"],
        "hidden": [(["A@x", "a@X", " b@y ", "B@Y"], ["a@x", "b@y"]), ([" ", "x@y"], ["x@y"])],
    },
    {
        "id": "sku-set",
        "requirement": "Trim leading zeroes, then keep the first occurrence of each numeric SKU. All-zero codes become 0.",
        "code": {
            "sku-a": "def repair(items):\n    return list(dict.fromkeys(v.lstrip('0') or '0' for v in items))\n",
            "sku-b": "def repair(items):\n    return [v.lstrip('0') or '0' for v in dict.fromkeys(items)]\n",
        },
        "visible": ["31", "09"],
        "hidden": [(["007", "7", "00", "0"], ["7", "0"]), (["56", "0056", "43"], ["56", "43"])],
    },
)


def write_json(path, value):
    with path.open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


def verified_feedback(training, directory):
    archived = json.loads((training / "native-decisions.json").read_text())
    rows = {r["actor"]: r for r in archived["rows"] if r["beat"] == 0}
    evaluated = {r["actor"]: r for r in score(archived, CASES) if r["beat"] == 0 and r["approved"]}
    case = CASES[0]
    task = hashlib.sha256(case["id"].encode()).hexdigest()
    result = {}
    with tempfile.TemporaryDirectory(prefix="bicameral-repair-evaluator-") as work:
        work = Path(work)
        evaluator = make_evaluator(work / "key.pem")
        for actor, outcome in evaluated.items():
            event = rows[actor]["event"]
            if event["Learned"] or event["Label"] != outcome["patch"]:
                raise ValueError("training feedback requires a direct signed patch")
            envelope = work / "decision.json"
            envelope.write_text(json.dumps(dict(Manifest=archived["manifest"], Event=event)))
            subprocess.run(["node", ROOT / "scripts/verify_event.mjs", envelope],
                           check=True, capture_output=True, timeout=10)
            status = "accepted" if outcome["accepted"] else "rejected"
            ticket = attest(work / "key.pem", event["ID"] + ":" + task,
                            dict(Label=status, ConfidenceBP=10000))
            result[actor] = dict(issue=case["id"], requirement=case["requirement"],
                                 chosen_patch=case["code"][outcome["patch"]],
                                 acceptance=status, decision=event["ID"], attestation=ticket)
    if set(result) != set(rows):
        raise ValueError("the training archive must contain evaluated feedback for both actors")
    write_json(directory / "training-feedback.json", dict(evaluator=evaluator, actors=result))
    return result


def launch(directory, case, seed, feedback, concise):
    directory.mkdir(mode=0o700)
    observations = create_observations(seed, [case])
    for actor, stream in observations.items():
        if actor in feedback:
            note = feedback[actor]
            stream[0]["Repair"]["past_verified_outcome"] = {
                name: note[name] for name in ("requirement", "chosen_patch", "acceptance")
            }
    inputs = directory / "observations.json"
    write_json(inputs, observations)
    trial = directory / "native-decisions.json"
    command = [sys.executable, ROOT / "scripts/krabb_native_swarm.py", "--arm", "F", "--beats", "1",
               "--clock-seed", "5", "--observations", inputs,
               "--max-provider-calls", "3", "--max-generated-per-call", "192"]
    if concise:
        command.append("--concise-repair")
    with trial.open("x") as output:
        outcome = subprocess.run(command, cwd=ROOT, timeout=160, stdout=output)
    recorded = json.loads(trial.read_text())
    rows = score(recorded, [case])
    receipts = [row["receipt_seconds"] for row in recorded["rows"] if "receipt_seconds" in row]
    calls = [call for records in recorded["inference_usage"].values() for call in records]
    result = dict(exit=outcome.returncode, accepted=sum(row["accepted"] for row in rows),
                  scheduled=len(rows), published=recorded["model_decisions"],
                  receipt_seconds=receipts, inference=dict(recorded_calls=len(calls),
                      prompt_tokens=sum(call.get("prompt_eval_count", 0) for call in calls),
                      generated_tokens=sum(call.get("eval_count", 0) for call in calls),
                      streams_with_counts=sum("eval_count" in call for call in calls)),
                  rows=rows)
    write_json(directory / "score.json", result)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--training", type=Path,
                        default=ROOT / "evidence/krabb-native-software-repair")
    parser.add_argument("--concise-prompt", action="store_true")
    args = parser.parse_args()
    base = args.directory.resolve()
    base.mkdir(mode=0o700, parents=True, exist_ok=False)
    plan = [{"seed": 128679, "issue": TRANSFER[0]["id"], "order": ["reset", "retained"]},
            {"seed": 128681, "issue": TRANSFER[1]["id"], "order": ["retained", "reset"]}]
    fingerprint = model_digest()
    binary_hashes = {str(path): hashlib.sha256((ROOT/path).read_bytes()).hexdigest()
                     for path in ("bin/bicameral-peer", "plugin/bin/krabb-plugin-bicameral",
                                  "scripts/krabb_native_swarm.py", "scripts/ollama_meter.py")}
    training_digest = hashlib.sha256((args.training/"native-decisions.json").read_bytes()).hexdigest()
    write_json(base / "design.json", dict(model="gemma4:latest", model_digest=fingerprint,
              artifacts=binary_hashes, training_digest=training_digest, period_ms=50000, concise_prompt=args.concise_prompt,
              purpose="exploratory retention feasibility", cases=plan,
              calls_per_actor=3, generated_per_call=192))
    feedback = verified_feedback(args.training, base)
    totals = []
    for case, block in zip(TRANSFER, plan):
        for arm in block["order"]:
            report = launch(base / f'{case["id"]}-{arm}', case, block["seed"],
                            feedback if arm == "retained" else {}, args.concise_prompt)
            if model_digest() != fingerprint or any(hashlib.sha256((ROOT/path).read_bytes()).hexdigest() != item
                                                     for path,item in binary_hashes.items()):
                raise RuntimeError("model or benchmark artifact changed during software trial")
            totals.append(dict(arm=arm, issue=case["id"], **report))
    write_json(base / "result.json", totals)
    print(json.dumps(totals, indent=2))


if __name__ == "__main__":
    main()
