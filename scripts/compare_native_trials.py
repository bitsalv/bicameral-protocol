"""Compute paired seed-level contrasts and bootstrap intervals from saved trials."""
import argparse
from collections import defaultdict
import json
from pathlib import Path
import random
from statistics import mean

from score_native_trial import score


def load(path):
    return json.loads(path.read_text())


def estimate(deltas, bootstrap_seed):
    rng = random.Random(bootstrap_seed)
    n = len(deltas)
    if n < 2:
        return dict(seeds=n, effect=mean(deltas), interval=None)
    sampled = sorted(mean(rng.choices(deltas, k=n)) for _ in range(10_000))
    return dict(seeds=n, effect=mean(deltas), interval=[sampled[249], sampled[9749]])


def recovery_metrics(result, actor_count):
    recoveries = result.get("recoveries", [])
    if not recoveries:
        return {}
    correct = 0
    slots = 0
    for recovery in recoveries:
        start = recovery["reversal"]
        end = start + recovery["recovery_horizon"]
        correct += sum(row["correct"] for row in result["per_beat"][start:end])
        slots += actor_count * recovery["recovery_horizon"]
    return dict(
        post_reversal_accuracy=correct / slots,
        recovery_fraction=mean(r["recovery_observed"] for r in recoveries),
        capped_recovery_beats=mean(
            r["recovery_confirmed_beats"] if r["recovery_observed"] else r["recovery_horizon"]
            for r in recoveries),
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("design", type=Path)
    parser.add_argument("--treatment", default="F")
    parser.add_argument("--control", default="A")
    parser.add_argument("--bootstrap-seed", type=int, default=2026)
    args = parser.parse_args()
    base = args.design.parent
    grouped = defaultdict(dict)
    for entry in load(args.design):
        if entry["arm"] not in (args.control, args.treatment):
            continue
        truth = load(base / entry["truth"])
        trial = load(base / entry["trial"])
        if trial.get("arm") != entry["arm"] or truth["seed"] != entry["seed"]:
            raise ValueError("trial arm or truth seed does not match design")
        unit = (entry["seed"], entry["repeat"])
        if entry["arm"] in grouped[unit]:
            raise ValueError("duplicate trial")
        grouped[unit][entry["arm"]] = (score(trial, truth), truth, trial["manifest"]["Members"])
    if not grouped:
        raise ValueError("no trials for this contrast")
    by_seed = defaultdict(list)
    for (seed, _), pair in grouped.items():
        if set(pair) != {args.control, args.treatment}:
            raise ValueError("unpaired repeat")
        treatment, truth_t, members_t = pair[args.treatment]
        control, truth_c, members_c = pair[args.control]
        if {m["ID"] for m in members_t} != {m["ID"] for m in members_c}:
            raise ValueError("paired runs used different actors")
        if truth_t != truth_c:
            raise ValueError("paired runs used different truth")
        acc = "scheduled_accuracy" if truth_t.get("scenario") == "stationary" else "balanced_accuracy"
        effects = dict(
            accuracy=treatment[acc] - control[acc],
            coverage=treatment["publication_coverage"] - control["publication_coverage"],
            wrong_consensus=treatment["wrong_consensus_beats"] - control["wrong_consensus_beats"],
        )
        recovery_t = recovery_metrics(treatment, len(members_t))
        recovery_c = recovery_metrics(control, len(members_c))
        effects.update({key: value - recovery_c[key] for key, value in recovery_t.items()})
        usage_t,usage_c=treatment.get("inference"),control.get("inference")
        if usage_t and usage_c and all(
                u["token_accounting_complete"] and u["recorded_calls"] for u in (usage_t,usage_c)):
            effects["prompt_tokens"] = usage_t["prompt_tokens"] - usage_c["prompt_tokens"]
            effects["generated_tokens"] = usage_t["generated_tokens"] - usage_c["generated_tokens"]
        by_seed[seed].append(effects)
    common = set.intersection(*(set(r) for values in by_seed.values() for r in values))
    pairs = [dict(seed=seed, repeats=len(values),
                  **{metric: mean(r[metric] for r in values) for metric in sorted(common)})
             for seed, values in sorted(by_seed.items())]
    metrics = {m: estimate([row[m] for row in pairs], args.bootstrap_seed)
               for m in pairs[0] if m not in ("seed", "repeats")}
    print(json.dumps(dict(treatment=args.treatment, control=args.control, metrics=metrics,
                          per_seed=pairs, bootstrap_seed=args.bootstrap_seed), indent=2))


if __name__ == "__main__":
    main()
