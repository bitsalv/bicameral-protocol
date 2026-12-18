"""Recompute coverage, recoveries and model-resource accounting from a frozen campaign."""
import argparse
from collections import Counter
import json
from pathlib import Path
from statistics import median

from compare_native_trials import recovery_metrics
from score_native_trial import decision_index, published_answer, score


def load(path):
    return json.loads(path.read_text())


def arm_results(path, arm, design, trials):
    budget = design["inference_budget"]
    max_calls = design["beats"] * budget["calls_per_slot"]
    results, published_receipts, late_completions = [], [], []
    usage_total = Counter()
    sensor_comparison = Counter(matched=0, changed=0, corrected=0, spoiled=0)
    accounting_complete = True
    for entry in trials:
        trial = load(path / entry["trial"])
        truth = load(path / entry["truth"])
        measured = score(trial, truth)
        observations = load((path / entry["truth"]).with_name("observations.json"))
        events = decision_index(trial)
        for row in trial["rows"]:
            if row["disposition"] != "published":
                continue
            sensed = observations[row["actor"]][row["beat"]]
            if sensed is None:
                continue
            reading = sensed["Label"]
            actual, _ = published_answer(trial["arm"], row, events)
            target = truth["states"][row["beat"]]
            sensor_comparison["matched" if reading == actual else "changed"] += 1
            sensor_comparison["corrected"] += reading != target and actual == target
            sensor_comparison["spoiled"] += reading == target and actual != target
        published_receipts.extend(row["receipt_seconds"] for row in trial["rows"]
                                  if row["disposition"] == "published" and "receipt_seconds" in row)
        usage = measured["inference"]
        accounting_complete &= usage["token_accounting_complete"]
        for key in ("admitted_calls", "budget_denied_calls", "observed_generation_violations",
                    "prompt_tokens", "generated_tokens"):
            usage_total[key] += usage[key]
        for actor, calls in trial["inference_usage"].items():
            admitted = [call for call in calls if not call.get("budget_denied")]
            for call in admitted:
                if call.get("stream_finished"):
                    for duration in ("load_duration", "prompt_eval_duration", "eval_duration", "total_duration"):
                        usage_total[duration + "_ns"] += call.get(duration, 0)
            if len(admitted) > max_calls or any(
                    not 1 <= call.get("num_predict_cap", 0) <= budget["generated_per_call"]
                    for call in admitted):
                raise ValueError(f"{arm} trial {entry['seed']} did not apply the frozen provider budget")
            for row in trial["rows"]:
                if actor != row["actor"] or not row.get("conversation_timeout"):
                    continue
                deadline = row["deadline_ms"] * 1000000
                late_completions.extend((call["finished_unix_ns"] - deadline) / 1e9
                                        for call in admitted if call.get("stream_finished") and
                                        call["started_unix_ns"] <= deadline < call["finished_unix_ns"])
        results.append(dict(seed=entry["seed"], repeat=entry["repeat"], slots=len(trial["rows"]),
                            dispositions=measured["dispositions"], scheduled_accuracy=measured["scheduled_accuracy"],
                            **recovery_metrics(measured, len(trial["manifest"]["Members"]))))
    dispositions = Counter()
    for trial in results:
        dispositions.update(trial["dispositions"])
    return dict(arm=arm, scheduled=sum(trial["slots"] for trial in results),
                dispositions=dict(dispositions), trials=results, inference=dict(usage_total),
                published_answers_vs_sensors=dict(sensor_comparison),
                recorded_stream_accounting_complete=accounting_complete,
                tail_accounting_note="A trial may end before a pending stream reaches the usage log.",
                median_published_receipt_seconds=median(published_receipts) if published_receipts else None,
                timed_out_slot_late_completions_seconds=late_completions)



def sensor_reference(path, entries):
    scheduled = correct = post_slots = post_correct = 0
    for item in entries:
        streams = load(path / item["observations"])
        truth = load(path / item["truth"])
        states = truth["states"]
        reversals = truth.get("reversals", [])
        for stream in streams.values():
            if len(stream) != len(states):
                raise ValueError("the observation stream does not cover every slot")
            scheduled += len(stream)
            hits = [observation is not None and observation["Label"] == state
                    for observation, state in zip(stream, states)]
            correct += sum(hits)
            if reversals:
                post_slots += len(states) - reversals[0]
                post_correct += sum(hits[reversals[0]:])
    return dict(scheduled=scheduled, correct=correct, post_reversal_slots=post_slots,
                post_reversal_correct=post_correct)

def report(path):
    design = load(path/"frozen-design.json")
    trials = load(path/"analysis-design.json")
    expected = {(seed, repeat, arm) for seed in design["seeds"]
                for repeat in range(design["repeats"]) for arm in design["arms"]}
    actual = {(trial["seed"], trial["repeat"], trial["arm"]) for trial in trials}
    if expected != actual or len(actual) != len(trials):
        raise ValueError("the report requires all frozen trial blocks exactly once")
    orders = Counter()
    observation_blocks = []
    for seed,repeat in sorted({(seed,repeat) for seed,repeat,_ in actual}):
        block = Path(f"seed-{seed}-repeat-{repeat}")
        info = load(path / block / "pilot-design.json")
        orders["".join(info["requested_arms"])] += 1
        observation_blocks.append(dict(observations=block/"observations.json", truth=block/"truth.json"))
    return dict(order_counts=dict(orders), post_hoc_sensor_reference=sensor_reference(path, observation_blocks),
                arms=[arm_results(path,arm,design,[t for t in trials if t["arm"]==arm]) for arm in design["arms"]])


if __name__=="__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("campaign",type=Path)
    args = parser.parse_args()
    print(json.dumps(report(args.campaign),indent=2))
