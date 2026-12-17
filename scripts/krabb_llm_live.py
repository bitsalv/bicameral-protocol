"""Run one signed LLM decision with Krabb's local Ollama provider."""

import hashlib
import json
import os
from pathlib import Path
import struct
import subprocess
import tempfile
import time
import uuid

from mesh_live import Peer, encode

ROOT = Path.cwd()


def main():
    krabb = Path(os.environ["KRABB"]).resolve()
    home = Path(os.environ["KRABB_HOME"]).resolve()
    if not (home / "config.toml").is_file():
        raise SystemExit("Use a dedicated KRABB_HOME with the official Ollama plugin configured")
    env = dict(os.environ, KRABB_HOME=str(home), KRABB_OLLAMA_HOST="http://127.0.0.1:11434")
    subprocess.run([krabb, "plugin", "install", "bicameral", "--source", ROOT / "plugin", "--yes"],
                   env=env, check=True, stdout=subprocess.DEVNULL, timeout=15)

    # Check the protocol frames against the installed plugin capability.
    requests = [
        {"jsonrpc": "2.0", "id": 1, "method": "hello"},
        {"jsonrpc": "2.0", "id": 2, "method": "tools/list"},
        {"jsonrpc": "2.0", "id": 3, "method": "bicameral_rules"},
        {"jsonrpc": "2.0", "id": 4, "method": "bicameral_rules",
         "params": {"arguments": {}, "host": {"session": "policy-test", "turn": "1"}}},
    ]
    exe = ROOT / "plugin/bin/krabb-plugin-bicameral"
    responses = [json.loads(line) for line in subprocess.check_output(
        [exe], text=True, timeout=5, input="\n".join(map(json.dumps, requests)) + "\n"
    ).splitlines()]
    assert "tool" in responses[0]["result"]["capabilities"]
    assert responses[1]["result"]["tools"][0]["name"] == "bicameral_rules"
    assert responses[2]["error"]["code"] == -32602
    assert "exactly one" in responses[3]["result"]["text"]

    # Warm the local model before starting the clock.
    reply = subprocess.check_output(
        [krabb, "ask", "--provider", "ollama", "--model", "gemma4:latest", "--json",
         "Reply with exactly the letter A."], text=True, env=env, timeout=60,
    )
    assert reply.strip() == "A", repr(reply)
    with tempfile.TemporaryDirectory() as td:
        path = Path(td)
        name = "llm-" + uuid.uuid4().hex[:8]
        peer = Peer(path / "peer", name, home)
        try:
            keys = [dict(ID=agent, Key=peer.key(agent)) for agent in ("anna", "bruno")]
            peer.start()
            seed = next(s for s in range(100) if int.from_bytes(
                hashlib.sha256(struct.pack(">q", s)).digest()[:8], "big") % 5 == 4)
            slow = os.environ.get("BICAMERAL_TEST_CLOCK") == "slow"
            version = "bicameral/0.1-slow" if slow else "bicameral/0.1"
            period = 50000 if slow else 5000
            epoch = time.time_ns() // 1_000_000
            if slow:
                epoch -= period - 2000
            manifest = dict(Version=version, Seed=seed, PeriodMS=period,
                            EpochUnixMS=epoch, Members=keys,
                            Edges=[["anna", "bruno"]])
            peer.call("init", encode(manifest))
            conf = dict(Mesh="demo", Instance=name, Actor="anna", Target="bruno", StartBeat=1,
                        Observations=[dict(Label="east", ConfidenceBP=9900)],
                        Model=dict(KrabbPath=str(krabb), Home=str(home), TimeoutMS=20000 if slow else 4400))
            file = path / "agent.json"
            file.write_text(json.dumps(conf))
            decision = json.loads(subprocess.check_output([ROOT / "bin/bicameral-agent", file],
                                                          text=True, timeout=20))
            assert decision["Event"] and decision["Output"] == "east" and decision["Reason"] == "llm-local", decision
            signed = peer.call("event", decision["Event"])
            assert signed["Actor"] == "anna" and signed["Beat"] == 1 and signed["Kind"] == "decision"
            bundle = path / "signed-event.json"
            bundle.write_text(json.dumps(dict(Manifest=manifest, Event=signed)))
            verification = json.loads(subprocess.check_output(
                ["node", ROOT / "scripts/verify_event.mjs", bundle], text=True, timeout=5))
            tampered = dict(signed, Label="tampered")
            bundle.write_text(json.dumps(dict(Manifest=manifest, Event=tampered)))
            rejected = subprocess.run(["node", ROOT / "scripts/verify_event.mjs", bundle],
                                      capture_output=True, timeout=5)
            assert rejected.returncode != 0
            print(json.dumps(dict(Provider="Krabb Ollama", Model="gemma4:latest",
                                  NativeToolRPCVerified=True, MissingContextRejected=True,
                                  ClockProfile=version, PeriodMS=period,
                                  SignedFixture=dict(Manifest=manifest, Event=signed),
                                  Decision=decision, SignatureVerified=verification["SignatureVerified"],
                                  IndependentVerifier=verification["Verifier"], TamperedEventRejected=True), indent=2))
        finally:
            peer.stop()


if __name__ == "__main__":
    main()
