"""Produce paired observation streams and an evaluator-only truth file."""
import argparse
import hashlib
import json
from pathlib import Path
import random


def rng(seed, stream):
    value = hashlib.sha256(f"bicameral-benchmark-v1:{seed}:{stream}".encode()).digest()
    return random.Random(int.from_bytes(value, "big"))


def generate(seed, beats, noise_bp, actors, scenario="reversal"):
    reversal = beats // 2
    initial = rng(seed, "environment").choice(("east", "west"))
    changed = "west" if initial == "east" else "east"
    changes = [reversal]
    if scenario == "repeated":
        changes = sorted({beats // 4, beats // 2, beats * 3 // 4} - {0})
    if scenario == "stationary":
        changes = []
    states = [changed if sum(beat >= index for index in changes) % 2 else initial
              for beat in range(beats)]
    streams = {}
    for actor in actors:
        sensor = rng(seed, actor)
        streams[actor] = [
            dict(Label=(("west" if state == "east" else "east")
                        if sensor.randrange(10000) < noise_bp else state),
                 ConfidenceBP=10000-noise_bp)
            for state in states
        ]
    truth = dict(states=states, reversals=changes, scenario=scenario, seed=seed)
    if changes:
        truth["reversal"] = changes[0]
    return streams, truth


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--seed", type=int, required=True)
    parser.add_argument("--beats", type=int, choices=range(2, 21), default=20, metavar="2..20")
    parser.add_argument("--noise-bp", type=int, default=2500)
    parser.add_argument("--actors", type=int, choices=range(2, 9), default=2, metavar="2..8")
    parser.add_argument("--scenario", choices=("reversal","repeated","stationary"), default="reversal")
    args = parser.parse_args()
    if not 0 <= args.noise_bp <= 5000:
        parser.error("--noise-bp must lie between 0 and 5000")
    actors = ("anna", "bruno", "carla", "dario", "emma", "fabio", "gina", "hugo")[:args.actors]
    streams, truth = generate(args.seed, args.beats, args.noise_bp, actors, args.scenario)
    args.directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    for name, value in (("observations.json", streams), ("truth.json", truth)):
        with (args.directory / name).open("x") as output:
            json.dump(value, output, indent=2)
            output.write("\n")


if __name__ == "__main__":
    main()
