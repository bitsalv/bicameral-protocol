"""Score one native trial offline against evaluator-only ground truth.

Truth JSON contains a "states" array indexed by beat and an optional "reversal"
beat. It is intentionally loaded only by this post-run command.
"""
import argparse
from collections import Counter
import json
from math import log2
from pathlib import Path


def score(trial, truth):
    states = truth["states"]
    actors = {member["ID"] for member in trial["manifest"]["Members"]}
    if not states or not actors or (len(set(states)) != 2 and truth.get("scenario") != "stationary"):
        raise ValueError("two true classes and scheduled actors are required except for stationary controls")
    rows = {(row["actor"], row["beat"]): row for row in trial["rows"]}
    expected = {(actor, beat) for actor in actors for beat in range(len(states))}
    if set(rows) != expected or len(rows) != len(trial["rows"]):
        raise ValueError("slot table must contain each scheduled actor and beat exactly once")
    events = {row["event"]["ID"]: row["event"] for row in rows.values() if "event" in row}
    events.update({event["ID"]: event for event in trial.get("dependencies", [])})
    classes, correct, outcomes = Counter(), Counter(), Counter()
    committed = hits = 0
    labels, origins = Counter(), Counter()
    per_beat = []
    for beat, state in enumerate(states):
        answers = Counter()
        for actor in actors:
            row = rows[actor, beat]
            disposition = row["disposition"]
            outcomes[disposition] += 1
            classes[state] += 1
            if disposition != "published":
                continue
            if trial.get("arm") in ("A", "B", "C", "G"):
                answer = row["answer"]
                if answer not in ("east", "west"):
                    raise ValueError("unknown control output label")
            else:
                event = row["event"]
                if event["Actor"] != actor or event["Beat"] != beat or not event["To"]:
                    raise ValueError("published event does not match the slot")
                seen = set()
                while event["Learned"]:
                    if event["ID"] in seen or event["Learned"] not in events:
                        raise ValueError("invalid or missing symbol ancestry")
                    seen.add(event["ID"])
                    event = events[event["Learned"]]
                answer = event["Label"]
                origins[event["ID"]] += 1
            if not answer:
                raise ValueError("missing symbol label")
            labels[answer] += 1
            committed += 1
            answers[answer] += 1
            if answer == state:
                correct[state] += 1
                hits += 1
        per_beat.append(dict(beat=beat, correct=answers[state],
                             wrong_consensus=any(label != state and 4 * count >= 3 * len(actors)
                                                 for label, count in answers.items())))
    def entropy(counts):
        total = sum(counts.values())
        return -sum((n / total) * log2(n / total) for n in counts.values()) if total else None
    longest = streak = 0
    for row in per_beat:
        streak = streak + 1 if row["wrong_consensus"] else 0
        longest = max(longest, streak)
    summary = dict(balanced_accuracy=(sum(correct[c] / n for c, n in classes.items()) / len(classes)
                                     if len(classes)==2 else None), scheduled_accuracy=hits/len(rows),
                   accuracy_given_publication=hits / committed if committed else None,
                   publication_coverage=committed / len(rows), dispositions=outcomes,
                   wrong_consensus_beats=sum(row["wrong_consensus"] for row in per_beat),
                   longest_wrong_consensus=longest,
                   label_entropy_bits=entropy(labels), symbol_origin_entropy_bits=entropy(origins),
                   distinct_symbol_origins=len(origins),
                   per_beat=per_beat)
    if "inference_usage" in trial:
        calls = [call for records in trial["inference_usage"].values() for call in records]
        complete = [call for call in calls if call.get("stream_finished") and
                    "prompt_eval_count" in call and "eval_count" in call]
        summary["inference"] = dict(
            recorded_calls=len(calls), calls_with_token_counts=len(complete),
            prompt_tokens=sum(call["prompt_eval_count"] for call in complete),
            generated_tokens=sum(call["eval_count"] for call in complete),
            token_accounting_complete=len(calls) == len(complete),
        )
    reversals = truth.get("reversals", [truth["reversal"]] if "reversal" in truth else [])
    if reversals != sorted(set(reversals)) or any(
            not isinstance(r, int) or not 0 <= r < len(states) for r in reversals):
        raise ValueError("reversals must be distinct scheduled beats in order")
    recovery = []
    for reversal, end in zip(reversals, reversals[1:] + [len(states)]):
        streak = 0
        delay = None
        first = None
        for row in per_beat[reversal:end]:
            if row["correct"] and first is None:
                first = row["beat"] - reversal + 1
            streak = streak + 1 if 4 * row["correct"] >= 3 * len(actors) else 0
            if streak == 3:
                delay = row["beat"] - reversal - 1
                break
        recovery.append(dict(reversal=reversal, recovery_beats=delay, recovery_horizon=end-reversal,
                             recovery_observed=delay is not None, first_correct_after_reversal=first))
    if recovery:
        summary["recoveries"] = recovery
        summary.update(recovery[0])
    return summary


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trial", type=Path)
    parser.add_argument("truth", type=Path)
    args = parser.parse_args()
    print(json.dumps(score(json.loads(args.trial.read_text()), json.loads(args.truth.read_text())), indent=2))


if __name__ == "__main__":
    main()
