"""Run a budgeted matrix of seed-paired Krabb trials without overwriting prior evidence."""
import argparse
import hashlib
import json
import os
import random
import signal
from pathlib import Path
import subprocess
import sys
import time

from krabb_turn_timing import ROOT
from run_paired_pilot import write_json


def coordinates(design):
    seeds, repeats, arms = design["seeds"], design["repeats"], design["arms"]
    if not seeds or len(set(seeds)) != len(seeds) or not all(isinstance(s,int) for s in seeds):
        raise ValueError("use distinct integer task seeds")
    if not 1 <= repeats <= 50 or not 1 <= len(arms) <= 7 or len(set(arms)) != len(arms):
        raise ValueError("invalid repeat count or arms")
    return [(seed, repeat) for seed in seeds for repeat in range(repeats)]


def balanced_order(arms, order_seed, block_index):
    order=list(arms)
    random.Random(order_seed).shuffle(order)
    start=block_index % len(order)
    return "".join(order[start:]+order[:start])


def run_block(command, timeout):
    with subprocess.Popen(command, cwd=ROOT, start_new_session=True) as process:
        try:
            status = process.wait(timeout=timeout)
        except (KeyboardInterrupt, subprocess.TimeoutExpired) as event:
            # The block is in its own process group. Its runners close the
            # private provider proxies and stop their daemons on interruption.
            for sig, grace in ((signal.SIGINT, 25), (signal.SIGTERM, 5), (signal.SIGKILL, 5)):
                if process.poll() is not None:
                    break
                try:
                    os.killpg(process.pid, sig)
                    process.wait(timeout=grace)
                except subprocess.TimeoutExpired:
                    continue
                except ProcessLookupError:
                    break
            if isinstance(event, KeyboardInterrupt):
                raise
            raise TimeoutError("campaign wall budget exhausted during a run") from event
        if status:
            raise subprocess.CalledProcessError(status, command)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("design", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    design = json.loads(args.design.read_text())
    matrix = coordinates(design)
    if design["wall_budget_seconds"] <= 0:
        parser.error("set a positive wall budget")
    directory = args.output.resolve()
    directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    frozen = directory / "frozen-design.json"
    if frozen.exists():
        if json.loads(frozen.read_text()) != design:
            raise ValueError("output already belongs to a different design")
    else:
        write_json(frozen, design)
    launch_log=directory/"launches.ndjson"
    with launch_log.open("a") as out:
        out.write(json.dumps({"started_unix":int(time.time()),"wall_budget_seconds":design["wall_budget_seconds"]})+"\n")
    start = time.monotonic()
    summary = []
    baseline = None
    strategy=design.get("order_strategy","seeded")
    if strategy not in ("seeded","balanced"):
        parser.error("order_strategy must be seeded or balanced")
    for index,(seed,repeat) in enumerate(matrix):
        block = directory / f"seed-{seed}-repeat-{repeat}"
        status = block / "analysis-design.json"
        if status.exists() and len(json.loads(status.read_text())) == len(design["arms"]):
            trial_design = json.loads(status.read_text())
        else:
            if block.exists():
                raise RuntimeError(f"preserved partial run at {block}")
            remaining = design["wall_budget_seconds"] - (time.monotonic()-start)
            if remaining <= 0:
                raise TimeoutError("campaign wall budget exhausted")
            order_hash=hashlib.sha256(f"{design['order_seed']}:{seed}:{repeat}".encode()).digest()
            order_seed=int.from_bytes(order_hash[:8],"big")
            command=[sys.executable, ROOT/"scripts/run_paired_pilot.py",block,
                "--seed",str(seed),"--order-seed",str(order_seed),"--arms",design["arms"],
                "--beats",str(design["beats"]),"--actors",str(design["actors"]),
                "--clock-seed",str(design["clock_seed"]),"--noise-bp",str(design["noise_bp"]),
                "--scenario",design["scenario"]]
            if strategy=="balanced":
                command.extend(["--arm-order",balanced_order(design["arms"],design["order_seed"],index)])
            if budget := design.get("inference_budget"):
                command.extend(["--max-calls-per-slot", str(budget["calls_per_slot"]),
                                "--max-generated-per-call", str(budget["generated_per_call"])])
            run_block(command,remaining)
            trial_design=json.loads(status.read_text())
        measured=json.loads((block/"pilot-design.json").read_text())
        identity=(measured["measured_model_digest"],measured["artifact_sha256"])
        if baseline is None:
            baseline=identity
        elif identity!=baseline:
            raise RuntimeError("artifact or model digest changed across trial blocks")
        for entry in trial_design:
            entry["repeat"]=repeat
            for key in ("trial","truth"):
                entry[key]=str(Path(block.name)/entry[key])
            summary.append(entry)
        write_json(directory/"analysis-design.json",summary)


if __name__ == "__main__":
    main()
