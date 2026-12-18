"""A loopback-only Ollama proxy that retains usage counters, never prompt contents."""
from http.client import HTTPConnection
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from threading import Lock, Thread
import time

INFERENCE = {"/api/chat", "/api/generate"}
STATUS = {"/api/version", "/api/tags", "/api/ps"}
COUNTERS = ("prompt_eval_count", "eval_count", "load_duration",
            "prompt_eval_duration", "eval_duration", "total_duration")


class OllamaMeter:
    def __init__(self, provider_port=11434, *, max_calls=None, max_generated=None):
        if (max_calls is None) != (max_generated is None) or (
                max_calls is not None and (max_calls < 1 or max_generated < 1)):
            raise ValueError("set both positive inference limits")
        self._metrics = []
        self._pending = {}
        self._admitted = 0
        self._lock = Lock()
        meter = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, fmt, *args):
                pass

            def do_GET(self):
                self.forward(b"")

            def do_POST(self):
                length = self.headers.get("Content-Length")
                if length is None or not length.isascii() or not length.isdigit() or int(length) > 2 << 20:
                    self.send_error(400)
                    return
                self.forward(self.rfile.read(int(length)))

            def budgeted_body(self, body, metric):
                try:
                    request = json.loads(body)
                    options = request.setdefault("options", {})
                    supplied = options.get("num_predict")
                except (ValueError, AttributeError):
                    self.send_error(400)
                    return None
                cap = min(max_generated, supplied) if type(supplied) is int and supplied > 0 else max_generated
                with meter._lock:
                    admitted = meter._admitted < max_calls
                    if admitted:
                        meter._admitted += 1
                    else:
                        meter._metrics.append(dict(metric, budget_denied=True, http_status=429,
                                                   finished_unix_ns=time.time_ns()))
                if not admitted:
                    self.send_error(429, "actor inference budget exhausted")
                    return None
                options["num_predict"] = cap
                metric["num_predict_cap"] = cap
                return json.dumps(request).encode()

            def forward(self, body):
                allowed = STATUS if self.command == "GET" else INFERENCE
                if self.path not in allowed:
                    self.send_error(404)
                    return
                tracked = self.path in INFERENCE
                started = time.time_ns()
                metric = {"route": self.path, "started_unix_ns": started}
                if tracked and max_calls is not None:
                    body = self.budgeted_body(body, metric)
                    if body is None:
                        return
                request = object()
                if tracked:
                    with meter._lock:
                        meter._pending[request] = dict(metric, stream_finished=False, pending=True)
                connection = HTTPConnection("127.0.0.1", provider_port, timeout=120)
                response = None
                pending = bytearray()

                def inspect(raw):
                    try:
                        message = json.loads(raw)
                    except (ValueError, UnicodeError):
                        return
                    if not isinstance(message, dict):
                        return
                    for key in COUNTERS:
                        value = message.get(key)
                        if type(value) is int and value >= 0:
                            metric[key] = value

                try:
                    headers = {"Content-Type": self.headers.get("Content-Type","application/json")}
                    connection.request(self.command,self.path,body=body or None,headers=headers)
                    response = connection.getresponse()
                    metric["http_status"] = response.status
                    self.send_response(response.status)
                    self.send_header("Content-Type",response.getheader("Content-Type","application/json"))
                    self.send_header("Connection","close")
                    self.end_headers()
                    while chunk := response.read1(8192):
                        if tracked:
                            pending.extend(chunk)
                            while (end := pending.find(b"\n")) != -1:
                                inspect(pending[:end])
                                del pending[:end+1]
                            if len(pending)>4<<20:
                                pending.clear()
                        self.wfile.write(chunk)
                        self.wfile.flush()
                    if pending and tracked:
                        inspect(pending)
                    metric["stream_finished"] = True
                except (OSError,ValueError):
                    if response is None:
                        self.send_error(502)
                    metric["stream_finished"] = False
                finally:
                    connection.close()
                    if tracked:
                        metric["finished_unix_ns"] = time.time_ns()
                        with meter._lock:
                            del meter._pending[request]
                            meter._metrics.append(metric)

        self._server = ThreadingHTTPServer(("127.0.0.1",0),Handler)
        self._thread = Thread(target=self._server.serve_forever,daemon=True)
        self._thread.start()

    @property
    def endpoint(self):
        return f"http://127.0.0.1:{self._server.server_port}"

    def metrics(self):
        with self._lock:
            rows = [*self._metrics, *self._pending.values()]
            return [dict(row) for row in sorted(rows, key=lambda row: row["started_unix_ns"])]

    def close(self):
        self._server.shutdown()
        self._server.server_close()
        self._thread.join(timeout=5)
