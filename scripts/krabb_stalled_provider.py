"""Measure how the native daemon reacts when a TUI caller leaves a stalled turn."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import select
import shutil
import subprocess
import tempfile
from threading import Event, Thread
import time

from krabb_turn_timing import run, stop_daemon, wait_ready

REPLY = b'{"model":"gemma4:latest","message":{"role":"assistant","content":"provider ready"},"done":true}\n'


def probe(krabb, template):
    arrived = Event()
    release = Event()
    disconnected = Event()
    finished = Event()
    routes = []

    class Provider(BaseHTTPRequestHandler):
        def log_message(self, fmt, *args):
            pass

        def do_GET(self):
            routes.append(self.path)
            options = {"/api/version": {"version": "0.12.0"},
                       "/api/tags": {"models": [{"name": "gemma4:latest", "model": "gemma4:latest"}]},
                       "/api/ps": {"models": []}}
            if self.path not in options:
                self.send_error(404)
                return
            raw = json.dumps(options[self.path]).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(raw)

        def do_POST(self):
            routes.append(self.path)
            if self.path != "/api/chat":
                self.send_error(404)
                return
            request = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
            stalling = any("Stall this fixture" in message.get("content", "")
                           for message in request["messages"])
            self.send_response(200)
            self.send_header("Content-Type", "application/x-ndjson")
            self.end_headers()
            if stalling:
                arrived.set()
                while not release.is_set():
                    ready, _, _ = select.select([self.connection], [], [], .05)
                    if ready and not self.connection.recv(1):
                        disconnected.set()
                        finished.set()
                        return
            try:
                self.wfile.write(REPLY)
            except OSError:
                disconnected.set()
            finally:
                if stalling:
                    finished.set()

    with tempfile.TemporaryDirectory(prefix="bicameral-stalled-provider-") as directory, \
            ThreadingHTTPServer(("127.0.0.1", 0), Provider) as server:
        server_thread = Thread(target=server.serve_forever, daemon=True)
        server_thread.start()
        home = Path(directory) / "home"
        home.mkdir(mode=0o700)
        for name in ("config.toml", "plugins.lock"):
            shutil.copyfile(template / name, home / name)
        shutil.copytree(template / "plugins", home / "plugins")
        env = dict(os.environ, KRABB_HOME=str(home),
                   KRABB_OLLAMA_HOST=f"http://127.0.0.1:{server.server_port}",
                   KRABB_OLLAMA_THINK="false", KRABB_OLLAMA_CONTEXT_LENGTH="32768", NO_PROXY="127.0.0.1,localhost")
        with (Path(directory) / "daemon.log").open("w") as log:
            daemon = subprocess.Popen([krabb.with_name("krabb-daemon")], env=env,
                                      stdout=log, stderr=log, start_new_session=True)
            try:
                wait_ready(krabb, env, daemon)
                with subprocess.Popen([krabb, "tui", "--session", "cancel-probe", "--once",
                                       "Stall this fixture"], env=env,
                                      stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL) as client:
                    if not arrived.wait(15):
                        client.kill()
                        raise RuntimeError(f"Krabb did not open a stalled request. Provider routes: {routes!r}")
                    started = time.monotonic()
                    client.kill()
                    client.wait(timeout=5)
                    client_seconds = time.monotonic() - started
                    within_window = disconnected.wait(4)
                    provider_seconds = time.monotonic() - started if within_window else None
                release.set()
                if not finished.wait(2):
                    raise RuntimeError("stall fixture failed to terminate")
                reply = run(krabb, env, "tui", "--session", "cancel-recovery", "--once",
                            "Respond with the fixture status", timeout=15)
                if "provider ready" not in reply:
                    raise RuntimeError("native daemon did not complete the follow-up turn")
                return dict(provider="controlled-loopback-stall", client_exit=client.returncode,
                            client_exit_seconds=client_seconds, provider_observation_seconds=4,
                            provider_disconnected_within_window=within_window,
                            provider_disconnect_seconds=provider_seconds, follow_up_turn=True)
            finally:
                release.set()
                stop_daemon(daemon)
                server.shutdown()
                server_thread.join(timeout=5)


if __name__ == "__main__":
    print(json.dumps(probe(Path(os.environ["KRABB"]).resolve(),
                           Path(os.environ["KRABB_HOME"]).resolve()), indent=2))
