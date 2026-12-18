"""Exercise the local usage meter with a deterministic streaming upstream."""
from http.client import HTTPConnection
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from threading import Event, Thread
import unittest
from unittest.mock import patch
from urllib.error import HTTPError
from urllib.request import Request, urlopen

from ollama_meter import OllamaMeter


class FakeProvider(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass

    def do_POST(self):
        self.rfile.read(int(self.headers["Content-Length"]))
        self.send_response(200)
        self.send_header("Content-Type","application/x-ndjson")
        self.end_headers()
        self.wfile.write(b'{"message":{"content":"private fixture"},"done":false}\n')
        self.wfile.write(b'{"done":true,"prompt_eval_count":17,"eval_count":3,"eval_duration":200}\n')


class OllamaMeterTests(unittest.TestCase):
    def test_usage_meter_forwards_stream_without_retaining_text(self):
        with ThreadingHTTPServer(("127.0.0.1",0),FakeProvider) as upstream:
            thread=Thread(target=upstream.serve_forever,daemon=True)
            thread.start()
            self.addCleanup(upstream.shutdown)
            with patch("ollama_meter.HTTPConnection",
                       side_effect=lambda *args,**kw:HTTPConnection("127.0.0.1",upstream.server_port,timeout=2)):
                meter=OllamaMeter()
                try:
                    request=Request(meter.endpoint+"/api/chat",data=b'{"model":"fixture"}')
                    with urlopen(request,timeout=5) as response:
                        self.assertIn(b"private fixture",response.read())
                    measured=meter.metrics()
                    self.assertEqual(len(measured),1)
                    self.assertEqual((measured[0]["prompt_eval_count"],measured[0]["eval_count"]),(17,3))
                    self.assertNotIn("private fixture",json.dumps(measured))
                finally:
                    meter.close()
            upstream.shutdown()


    def test_budget_caps_generation_and_denies_an_extra_request(self):
        admitted = []

        class InspectProvider(FakeProvider):
            def do_POST(self):
                raw = self.rfile.read(int(self.headers["Content-Length"]))
                admitted.append(json.loads(raw)["options"]["num_predict"])
                self.send_response(200)
                self.end_headers()
                self.wfile.write(b'{"done":true,"eval_count":3}\n')

        with ThreadingHTTPServer(("127.0.0.1", 0), InspectProvider) as upstream:
            thread = Thread(target=upstream.serve_forever, daemon=True)
            thread.start()
            meter = OllamaMeter(upstream.server_port, max_calls=2, max_generated=20)
            try:
                for supplied in (-1, 8, 1):
                    payload = json.dumps({"options": {"num_predict": supplied}}).encode()
                    request = Request(meter.endpoint + "/api/chat", data=payload)
                    if supplied == 1:
                        with self.assertRaises(HTTPError) as error:
                            urlopen(request, timeout=5)
                        self.assertEqual(error.exception.code, 429)
                        error.exception.close()
                    else:
                        with urlopen(request, timeout=5) as response:
                            response.read()
                self.assertEqual(admitted, [20, 8])
                self.assertTrue(meter.metrics()[-1]["budget_denied"])
            finally:
                meter.close()
                upstream.shutdown()


    def test_usage_snapshot_retains_an_open_stream(self):
        started, release = Event(), Event()

        class SlowProvider(FakeProvider):
            def do_POST(self):
                self.rfile.read(int(self.headers["Content-Length"]))
                self.send_response(200)
                self.end_headers()
                started.set()
                if release.wait(5):
                    self.wfile.write(b'{"done":true,"eval_count":3}\n')

        with ThreadingHTTPServer(("127.0.0.1", 0), SlowProvider) as upstream:
            Thread(target=upstream.serve_forever, daemon=True).start()
            meter = OllamaMeter(upstream.server_port, max_calls=2, max_generated=20)
            request = Request(meter.endpoint + "/api/chat", data=b'{"options":{}}')
            response = urlopen(request, timeout=5)
            try:
                self.assertTrue(started.wait(5))
                open_calls = meter.metrics()
                self.assertEqual(len(open_calls), 1)
                self.assertTrue(open_calls[0]["pending"])
                self.assertFalse(open_calls[0]["stream_finished"])
                release.set()
                response.read()
                done = meter.metrics()
                self.assertEqual(done[0]["eval_count"], 3)
                self.assertNotIn("pending", done[0])
            finally:
                release.set()
                response.close()
                meter.close()
                upstream.shutdown()


if __name__=="__main__":
    unittest.main()
