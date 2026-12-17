"""Run a bounded excluded pilot through actual Krabb sessions and score saved trials."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import urllib.request

from krabb_turn_timing import ROOT
from native_trial_inputs import generate, rng
from score_native_trial import score


def model_digest():
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    with opener.open("http://127.0.0.1:11434/api/tags", timeout=5) as response:
        models = json.load(response)["models"]
    matches = [model for model in models if model["name"] == "gemma4:latest"
               and model["details"]["format"] == "gguf" and not model.get("remote_host")]
    if len(matches) != 1:
        raise RuntimeError("expected one local Gemma GGUF")
    return matches[0]["digest"]


def write_json(path, data):
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(data, indent=2) + "\n")
    temporary.replace(path)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--seed", type=int, required=True)
    parser.add_argument("--beats", type=int, choices=range(2, 21), default=4, metavar="2..20")
    parser.add_argument("--arms", default="ABF")
    parser.add_argument("--actors", type=int, choices=range(2, 9), default=2, metavar="2..8")
    parser.add_argument("--noise-bp", type=int, default=2500)
    parser.add_argument("--clock-seed", type=int, default=5)
    parser.add_argument("--order-seed", type=int)
    parser.add_argument("--arm-order", help="Explicit permutation of the declared arms.")
    parser.add_argument("--scenario", choices=("reversal","repeated","stationary"), default="reversal")
    parser.add_argument("--max-calls-per-slot", type=int)
    parser.add_argument("--max-generated-per-call", type=int)
    args = parser.parse_args()
    limits = (args.max_calls_per_slot, args.max_generated_per_call)
    if any(value is not None for value in limits) and not all(
            value is not None and value > 0 for value in limits):
        parser.error("set both positive provider budget limits")
    inference_budget = (dict(calls_per_actor_run=args.beats * args.max_calls_per_slot,
                             generated_per_call=args.max_generated_per_call)
                        if args.max_calls_per_slot is not None else None)
    arms = list(args.arms)
    if not arms or len(set(arms)) != len(arms) or any(arm not in "ABCDEFG" for arm in arms):
        parser.error("--arms must be a nonempty sequence of distinct letters A–G")
    args.directory.mkdir(mode=0o700, parents=True, exist_ok=False)
    directory = args.directory.resolve()
    actors = ("anna", "bruno", "carla", "dario", "emma", "fabio", "gina", "hugo")[:args.actors]
    if not 0 <= args.noise_bp <= 5000:
        parser.error("--noise-bp must lie between 0 and 5000")
    streams, truth = generate(args.seed, args.beats, args.noise_bp, actors, args.scenario)
    write_json(directory / "observations.json", streams)
    write_json(directory / "truth.json", truth)
    order_seed = args.seed if args.order_seed is None else args.order_seed
    if args.arm_order:
        if sorted(args.arm_order)!=sorted(arms):
            parser.error("--arm-order must be a permutation of --arms")
        arms=list(args.arm_order)
    else:
        rng(order_seed, "arm-order").shuffle(arms)
    if abs(args.clock_seed) >= 1 << 53:
        parser.error("clock seed outside the manifest range")
    bucket = int.from_bytes(hashlib.sha256(args.clock_seed.to_bytes(8, "big", signed=True)).digest()[:8],
                            "big") % 5
    period = 30000 + 5000*bucket
    digest = model_digest()
    revision = subprocess.check_output(["git", "-C", ROOT, "rev-parse", "HEAD"], text=True).strip()
    dirty = bool(subprocess.check_output(["git", "-C", ROOT, "status", "--porcelain"], text=True).strip())
    artifacts = ("scripts/run_native_campaign.py", "scripts/run_paired_pilot.py",
                 "scripts/krabb_turn_timing.py", "scripts/mesh_live.py",
                 "scripts/sensor_attestation.py", "scripts/native_trial_inputs.py", "scripts/ollama_meter.py",
                 "plugin/krabb-plugin.toml", "scripts/krabb_direct_baselines.py",
                 "scripts/krabb_native_swarm.py", "scripts/krabb_native_commit.py",
                 "scripts/score_native_trial.py", "bin/bicameral-peer",
                 "plugin/bin/krabb-plugin-bicameral")
    checksums = {name: hashlib.sha256((ROOT / name).read_bytes()).hexdigest() for name in artifacts}
    write_json(directory / "pilot-design.json", dict(seed=args.seed, order_seed=order_seed, requested_arms=arms,
               beats=args.beats, actors=actors, noise_bp=args.noise_bp, clock_seed=args.clock_seed,
               period_ms=period, scenario=args.scenario, measured_model_digest=digest,
               revision=revision, dirty_worktree=dirty, artifact_sha256=checksums,
               inference_budget=inference_budget, purpose="exploratory benchmark block"))
    design, assessments = [], []
    for arm in arms:
        if model_digest() != digest:
            raise RuntimeError("model digest changed")
        print(f"Starting arm {arm}", file=sys.stderr, flush=True)
        is_native = arm in "DEF"
        script = "krabb_native_swarm.py" if is_native else "krabb_direct_baselines.py"
        command = [sys.executable, ROOT / "scripts" / script, "--arm", arm,
                   "--observations", directory / "observations.json"]
        if is_native:
            command.extend(["--beats", str(args.beats), "--clock-seed", str(args.clock_seed)])
        else:
            command.extend(["--period-ms", str(period)])
        if inference_budget:
            command.extend(["--max-provider-calls", str(inference_budget["calls_per_actor_run"]),
                            "--max-generated-per-call", str(inference_budget["generated_per_call"])])
        target = directory / f"arm-{arm}.json"
        with target.open("x") as output:
            result = subprocess.run(command, cwd=ROOT, env=os.environ, stdout=output,
                                    timeout=(args.beats + 3) * 50)
        if model_digest() != digest:
            raise RuntimeError("model digest changed during trial")
        if any(hashlib.sha256((ROOT / name).read_bytes()).hexdigest() != expected
               for name,expected in checksums.items()):
            raise RuntimeError("a benchmark artifact changed during the pilot")

        trial = json.loads(target.read_text())
        assessments.append(dict(arm=arm, return_code=result.returncode, **score(trial, truth)))
        design.append(dict(arm=arm, seed=args.seed, repeat=0, trial=target.name, truth="truth.json"))
        write_json(directory / "analysis-design.json", design)
        write_json(directory / "scores.json", assessments)
    print(json.dumps(assessments, indent=2))


if __name__ == "__main__":
    main()
