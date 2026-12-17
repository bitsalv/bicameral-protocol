"""Measure read-only native tool turns with an isolated Krabb daemon."""
import concurrent.futures
import json
import math
import os
from pathlib import Path
import shlex
import signal
import shutil
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
PROMPT = ("Call bicameral_rules twice as separate tool calls. "
          "After the second result, report its first rule. Use empty arguments.")


def run(krabb, env, *args, timeout=120):
    return subprocess.run([krabb, *args], env=env, text=True,
                          capture_output=True, check=True, timeout=timeout).stdout


def stop_daemon(daemon):
    # Each test daemon owns a process group, including late plugin children.
    for sig in (signal.SIGTERM, signal.SIGKILL):
        try:
            os.killpg(daemon.pid, sig)
        except ProcessLookupError:
            pass
        try:
            daemon.wait(timeout=10)
        except subprocess.TimeoutExpired:
            continue
        if sig == signal.SIGKILL:
            return
    if daemon.poll() is None:
        raise TimeoutError("test daemon did not stop")


def wait_ready(krabb, env, daemon):
    for _ in range(80):
        if daemon.poll() is not None:
            raise RuntimeError("Krabb daemon exited during startup")
        status = json.loads(run(krabb, env, "status", "--json", timeout=5))
        if status["daemon"] == "running":
            return
        time.sleep(0.25)
    raise RuntimeError("Krabb daemon never became ready")


def sample(krabb, env, session, phase):
    start = time.time_ns()
    reply = run(krabb, env, "tui", "--session", session, "--once", PROMPT)
    return dict(session="tui-" + session, phase=phase, start=start, end=time.time_ns(),
                result_mentioned="local observation" in reply.lower())


def summarize(values):
    values = sorted(values)
    return dict(count=len(values), p50=round(values[math.ceil(len(values) * .5) - 1], 3),
                p95=round(values[math.ceil(len(values) * .95) - 1], 3),
                maximum=round(values[-1], 3))


def main():
    krabb = Path(os.environ["KRABB"]).resolve()
    template = Path(os.environ["KRABB_HOME"]).resolve()
    with tempfile.TemporaryDirectory(prefix="bicameral-timing-") as work:
        work = Path(work)
        home = work / "home"
        home.mkdir(mode=0o700)
        for name in ("config.toml", "plugins.lock"):
            shutil.copyfile(template / name, home / name)
        shutil.copytree(template / "plugins", home / "plugins")
        env = dict(os.environ, KRABB_HOME=str(home), KRABB_OLLAMA_HOST="http://127.0.0.1:11434",
                   KRABB_OLLAMA_CONTEXT_LENGTH="32768", KRABB_OLLAMA_THINK="false",
                   NO_PROXY="127.0.0.1,localhost")
        stage = work / "plugin"
        (stage / "bin").mkdir(parents=True)
        shutil.copyfile(ROOT / "plugin/krabb-plugin.toml", stage / "krabb-plugin.toml")
        trace = work / "trace.ndjson"
        trace.touch(mode=0o600)
        launcher = stage / "bin/krabb-plugin-bicameral"
        executable = ROOT / "plugin/bin/krabb-plugin-bicameral"
        launcher.write_text("#!/bin/sh\nexport BICAMERAL_TRACE_FD3=1\nexec " +
                            shlex.quote(str(executable)) + " 3>>" + shlex.quote(str(trace)) + "\n")
        launcher.chmod(0o700)
        # Activate from a fresh install to update Krabb's executable lock.
        run(krabb, env, "plugin", "install", "bicameral", "--source", stage, "--yes")
        samples = []
        for phase in ("first", "restart"):
            with (work / "daemon.log").open("a") as log:
                daemon = subprocess.Popen([krabb.with_name("krabb-daemon")], env=env,
                                          stdout=log, stderr=log, start_new_session=True)
                try:
                    wait_ready(krabb, env, daemon)
                    samples.append(sample(krabb, env, "timing-a", phase))
                    if phase == "first":
                        samples.append(sample(krabb, env, "timing-a", "warm"))
                        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
                            futures = [pool.submit(sample, krabb, env, name, "parallel")
                                       for name in ("timing-a", "timing-b")]
                            samples.extend(future.result() for future in futures)
                finally:
                    stop_daemon(daemon)
        traces = [json.loads(line) for line in trace.read_text().splitlines()]
        records = []
        seen_turns = {}
        for row in samples:
            calls = [e for e in traces if e["session"] == row["session"]
                     and row["start"] <= e["received_unix_ns"] <= row["end"]]
            turns = {e["turn"] for e in calls}
            if not calls or not row["result_mentioned"] or len(turns) != 1:
                raise RuntimeError(f"Unexpected native tool calls for {row['phase']}: {calls!r}")
            turn = next(iter(turns))
            turn_alias = seen_turns.setdefault((row["session"], turn), len(seen_turns) + 1)
            records.append(dict(session=row["session"], phase=row["phase"], calls=len(calls),
                                host_turn_alias=turn_alias,
                                first_tool_seconds=(calls[0]["received_unix_ns"] - row["start"]) / 1e9,
                                last_tool_seconds=(calls[-1]["result_ready_unix_ns"] - row["start"]) / 1e9,
                                reply_seconds=(row["end"] - row["start"]) / 1e9,
                                tool_durations_ms=[(c["result_ready_unix_ns"] -
                                                    c["received_unix_ns"]) / 1e6 for c in calls]))
        if not any(row["calls"] > 1 for row in records):
            raise RuntimeError("No sampled turn made multiple tool calls")
        print(json.dumps(dict(samples=records, session_stable_across_restart=True,
                              turn_identity_reused=len(seen_turns) < len(records),
                              unique_turns=len(seen_turns),
                              seconds={metric: summarize([r[metric] for r in records])
                                       for metric in ("first_tool_seconds", "last_tool_seconds",
                                                      "reply_seconds")}), indent=2))


if __name__ == "__main__":
    main()
