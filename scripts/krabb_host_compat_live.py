"""Check plugin installation and live tool dispatch on release host binaries."""
import argparse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import shlex
import shutil
import subprocess
import tempfile
from threading import Thread

from krabb_turn_timing import ROOT, run, stop_daemon, wait_ready


def trial(krabb, template):
    calls = []

    class ScriptedOllama(BaseHTTPRequestHandler):
        def log_message(self, fmt, *args):
            pass

        def do_GET(self):
            value = {"/api/version": {"version":"0.12.0"},
                     "/api/tags": {"models":[{"name":"gemma4:latest","model":"gemma4:latest"}]},
                     "/api/ps": {"models":[]}}.get(self.path)
            if value is None:
                self.send_error(404)
                return
            self.send_reply(value, "application/json")

        def do_POST(self):
            if self.path != "/api/chat":
                self.send_error(404)
                return
            raw = self.rfile.read(int(self.headers["Content-Length"]))
            request = json.loads(raw)
            tools = {tool["function"]["name"] for tool in request.get("tools", [])}
            has_result = any(message["role"] == "tool" for message in request["messages"])
            calls.append(dict(rules_advertised="bicameral_rules" in tools, prior_tool_result=has_result))
            if not has_result:
                if "bicameral_rules" not in tools or len(calls) != 1:
                    self.send_error(400)
                    return
                message = dict(role="assistant",content="",tool_calls=[
                    {"function":{"name":"bicameral_rules","arguments":{}}}])
            else:
                message = dict(role="assistant",content="The compatibility rule arrived.")
            self.send_reply(dict(model="gemma4:latest",message=message,done=True), "application/x-ndjson")

        def send_reply(self, value, kind):
            raw = (json.dumps(value)+"\n").encode()
            self.send_response(200)
            self.send_header("Content-Type",kind)
            self.send_header("Content-Length",str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)

    with tempfile.TemporaryDirectory(prefix="bicameral-host-interop-") as directory, \
            ThreadingHTTPServer(("127.0.0.1",0),ScriptedOllama) as server:
        server_thread = Thread(target=server.serve_forever,daemon=True)
        server_thread.start()
        root = Path(directory)
        home, stage, trace = root/"home", root/"plugin", root/"trace.ndjson"
        home.mkdir(mode=0o700)
        for name in ("config.toml","plugins.lock"):
            shutil.copyfile(template/name,home/name)
        shutil.copytree(template/"plugins",home/"plugins")
        (stage/"bin").mkdir(parents=True)
        shutil.copyfile(ROOT/"plugin/krabb-plugin.toml",stage/"krabb-plugin.toml")
        launcher = stage/"bin/krabb-plugin-bicameral"
        executable = ROOT/"plugin/bin/krabb-plugin-bicameral"
        launcher.write_text("#!/bin/sh\nexport BICAMERAL_TRACE_FD3=1\nexec "+
                            shlex.quote(str(executable))+' "$@" 3>>'+shlex.quote(str(trace))+"\n")
        launcher.chmod(0o700)
        trace.touch(mode=0o600)
        env = dict(os.environ, KRABB_HOME=str(home),
                   KRABB_OLLAMA_HOST=f"http://127.0.0.1:{server.server_port}",
                   KRABB_OLLAMA_CONTEXT_LENGTH="32768", KRABB_OLLAMA_THINK="false",
                   NO_PROXY="127.0.0.1,localhost")
        try:
            revision = json.loads(run(krabb,env,"version","--json",timeout=10))
            try:
                run(krabb,env,"--debug","plugin","install","bicameral","--source",stage,"--yes",timeout=20)
            except subprocess.CalledProcessError as error:
                if "needs Krabb 0.1.1 or newer" in error.stderr:
                    return dict(version=revision, installation=False, tool_dispatch=False,
                                rejection="plugin declares Krabb 0.1.1 as the minimum host version")
                raise RuntimeError(error.stderr.strip() or error.stdout.strip()) from error
            with (root/"daemon.log").open("w") as log:
                daemon = subprocess.Popen([krabb.with_name("krabb-daemon")],env=env,
                                          stdout=log,stderr=log,start_new_session=True)
                try:
                    wait_ready(krabb,env,daemon)
                    reply = run(krabb,env,"tui","--session","compatibility","--once",
                                "Call the Bicameral rules tool.",timeout=30)
                finally:
                    stop_daemon(daemon)
            dispatch = [json.loads(line) for line in trace.read_text().splitlines()]
            assert "compatibility rule arrived" in reply and dispatch and calls[-1]["prior_tool_result"]
            assert any(row.get("session")=="tui-compatibility" and row.get("turn") for row in dispatch)
            return dict(version=revision, installation=True, tool_dispatch=True,
                        provider="scripted-loopback-tool-caller", provider_calls=calls)
        finally:
            server.shutdown()
            server_thread.join(timeout=5)


if __name__=="__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("krabb", nargs="+", type=Path)
    args = parser.parse_args()
    template = Path(os.environ["KRABB_HOME"]).resolve()
    print(json.dumps([trial(path.resolve(),template) for path in args.krabb],indent=2))
