"""Run independent agents and ordinary exchange controls on the same local sensor traces."""
import argparse
import concurrent.futures
import contextlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid

from krabb_native_commit import prepare_host
from krabb_turn_timing import run, stop_daemon, wait_ready
from ollama_meter import OllamaMeter

def wait_until(milliseconds):
    while time.time_ns() // 1_000_000 < milliseconds:
        time.sleep(.05)


def read_reports(directory, actor, start, end):
    reports = []
    for beat in range(max(start, 0), end):
        try:
            row = json.loads((directory / f"{actor}-{beat}.json").read_text())
        except FileNotFoundError:
            continue
        if row["disposition"] == "published":
            reports.append(dict(beat=beat, label=row["answer"]))
    return reports


def capture_report(trace, session, deadline, require_reveal=False):
    revealed = not require_reveal
    for line in trace.read_text().splitlines(keepends=True):
        if not line.endswith("\n"):
            continue
        call = json.loads(line)
        if call["session"] != "tui-" + session or call["received_unix_ns"] >= deadline * 1_000_000:
            continue
        if call.get("method") == "benchmark_reveal":
            revealed = True
        if revealed and call.get("method","benchmark_report") == "benchmark_report":
            return call
    return None


def actor_condition(krabb, env, actor, neighbors, arm, streams, start, period, directory, trace, context):
    records = []
    for beat, observation in enumerate(streams):
        opened = start + beat * period
        deadline = opened + period
        wait_until(opened)
        data = {"observation": observation, "own_reports": read_reports(directory, actor, beat - 20, beat)}
        if arm != "A":
            data["neighbor_reports"] = {peer: read_reports(directory, peer, beat - (1 if arm in ("B","G") else 20), beat) for peer in neighbors}
        session = "control-" + uuid.uuid4().hex[:12]
        row = dict(actor=actor, beat=beat, deadline_ms=deadline, disposition="missed")
        prompt = ("Estimate the hidden state. Use the private observation and any reports supplied as data. "
                  'Call benchmark_report once with your answer: east, west, or pass.\n'
                  + json.dumps(data, separators=(",", ":")))
        if arm == "G":
            path = context / ("tui-" + session + ".json")
            fd = os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
            with os.fdopen(fd,"w") as stream:
                json.dump(data,stream)
            prompt = ("From the private observation, call benchmark_reveal with your provisional answer. "
                      "After that reveals ordinary neighbor reports, call benchmark_report with your final answer.\n"
                      + json.dumps({"observation":observation},separators=(",",":")))
        now = time.time_ns() // 1_000_000
        if now < deadline:
            attempt = time.monotonic()
            try:
                run(krabb, env, "tui", "--session", session, "--once", prompt,
                    timeout=max(.1, (deadline - now) / 1000))
            except subprocess.TimeoutExpired:
                row["conversation_timeout"] = True
            except subprocess.CalledProcessError:
                row["conversation_failed"] = True
            row["elapsed_seconds"] = time.monotonic() - attempt
            recorded = capture_report(trace, session, deadline, require_reveal=arm == "G")
            if recorded:
                row["receipt_seconds"] = (recorded["received_unix_ns"] - now * 1_000_000) / 1e9
                if recorded["answer"] == "pass":
                    row["disposition"] = "voluntary-pass"
                else:
                    row.update(answer=recorded["answer"], disposition="published")
        path = directory / f"{actor}-{beat}.json"
        pending = path.with_suffix(".tmp")
        pending.write_text(json.dumps(row))
        pending.replace(path)
        records.append(row)
    return records


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--arm", choices=("A", "B", "C", "G"), required=True)
    parser.add_argument("--observations", type=Path, required=True)
    parser.add_argument("--period-ms", type=int, default=45000)
    parser.add_argument("--max-provider-calls", type=int)
    parser.add_argument("--max-generated-per-call", type=int)
    args = parser.parse_args()
    streams = json.loads(args.observations.read_text())
    actors = sorted(streams)
    if (not 2 <= len(actors) <= 8 or any(
            len(a) > 10 or not a.isascii() or not a.isalnum() or not a.islower() for a in actors)
            or len({len(v) for v in streams.values()}) != 1
            or not 1 <= len(streams[actors[0]]) <= 20 or not 3000 <= args.period_ms <= 60000):
        parser.error("expected a paired input stream and a supported clock period")
    krabb = Path(os.environ["KRABB"]).resolve()
    template = Path(os.environ["KRABB_HOME"]).resolve()
    with tempfile.TemporaryDirectory(prefix="bicameral-controls-") as directory, contextlib.ExitStack() as cleanup:
        root = Path(directory)
        envs, traces, contexts, meters = [], [], [], []
        for actor in actors:
            directory = root / actor
            directory.mkdir(mode=0o700)
            context = directory/"context" if args.arm=="G" else None
            if context is not None:
                context.mkdir(mode=0o700)
            home, env, trace = prepare_host(directory, template, krabb, control_context=context)
            meter = OllamaMeter(max_calls=args.max_provider_calls,
                                max_generated=args.max_generated_per_call)
            cleanup.callback(meter.close)
            env["KRABB_OLLAMA_HOST"] = meter.endpoint
            meters.append(meter)
            log = cleanup.enter_context((home / "daemon.log").open("w"))
            daemon = subprocess.Popen([krabb.with_name("krabb-daemon")], env=env, stdout=log, stderr=log, start_new_session=True)
            cleanup.callback(stop_daemon, daemon)
            wait_ready(krabb, env, daemon)
            envs.append(env)
            traces.append(trace)
            contexts.append(context)
        start = time.time_ns() // 1_000_000 + 1500
        with concurrent.futures.ProcessPoolExecutor(max_workers=len(actors)) as pool:
            outcomes = [pool.submit(actor_condition, krabb, env, actor,
                                    sorted({actors[(i-1)%len(actors)], actors[(i+1)%len(actors)]}),
                                    args.arm, streams[actor], start,args.period_ms,root,traces[i],contexts[i])
                        for i,(env,actor) in enumerate(zip(envs,actors))]
            rows = [row for future in outcomes for row in future.result()]
        print(json.dumps(dict(arm=args.arm,
                              manifest=dict(PeriodMS=args.period_ms, EpochUnixMS=start,
                                            Members=[dict(ID=actor) for actor in actors]),
                              rows=rows, inference_usage={a:m.metrics() for a,m in zip(actors,meters)}), indent=2))


if __name__ == "__main__":
    main()
