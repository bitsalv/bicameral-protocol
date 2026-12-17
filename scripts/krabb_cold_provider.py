"""Measure cold and warm chat through Krabb and an idle local Ollama provider."""
import argparse
from contextlib import ExitStack
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time
from urllib.request import urlopen

from krabb_turn_timing import run, stop_daemon, wait_ready
from ollama_meter import OllamaMeter


def loaded_models(endpoint):
    with urlopen(endpoint + "/api/ps", timeout=1) as response:
        return json.load(response)["models"]


def probe(krabb, template, port):
    with tempfile.TemporaryDirectory(prefix="bicameral-cold-krabb-") as work, ExitStack() as cleanup:
        work = Path(work)
        home = work / "krabb"
        home.mkdir(mode=0o700)
        for name in ("config.toml", "plugins.lock"):
            shutil.copyfile(template / name, home / name)
        shutil.copytree(template / "plugins", home / "plugins")
        endpoint = f"http://127.0.0.1:{port}"
        if loaded_models(endpoint):
            raise RuntimeError("cold timing requires an idle provider with no loaded models")
        meter = OllamaMeter(provider_port=port)
        cleanup.callback(meter.close)
        env = dict(os.environ, KRABB_HOME=str(home), KRABB_OLLAMA_HOST=meter.endpoint,
                   KRABB_OLLAMA_CONTEXT_LENGTH="32768", KRABB_OLLAMA_THINK="false",
                   NO_PROXY="127.0.0.1,localhost")
        krabb_log = cleanup.enter_context((work / "krabb.log").open("w"))
        daemon = subprocess.Popen([krabb.with_name("krabb-daemon")], env=env,
                                  stdout=krabb_log, stderr=krabb_log, start_new_session=True)
        cleanup.callback(stop_daemon, daemon)
        wait_ready(krabb, env, daemon)
        samples = []
        for phase in ("cold", "warm"):
            index = len(meter.metrics())
            start = time.monotonic()
            reply = run(krabb, env, "tui", "--session", phase, "--once",
                        "Reply with only the word orchard.", timeout=150)
            elapsed = time.monotonic() - start
            counters = meter.metrics()[index:]
            if "orchard" not in reply.lower() or not counters or any(
                    "eval_count" not in row or not row["stream_finished"] for row in counters):
                details = {
                    "phase": phase,
                    "reply_matched": "orchard" in reply.lower(),
                    "provider_calls": counters,
                }
                raise RuntimeError("cold-provider probe failed: " + json.dumps(details))
            samples.append(dict(phase=phase, reply_seconds=elapsed, counters=counters))
        running = loaded_models(endpoint)
        return dict(samples=samples, context_length=32768, provider_preexisting=True,
                    provider_loaded_models=[
            {key: model[key] for key in ("name", "digest", "size_vram") if key in model} for model in running])


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--idle-provider-port", type=int, default=11434,
                        help="use an existing empty loopback Ollama instance without restarting it")
    args = parser.parse_args()
    print(json.dumps(probe(Path(os.environ["KRABB"]).resolve(),
                           Path(os.environ["KRABB_HOME"]).resolve(),
                           args.idle_provider_port), indent=2))
