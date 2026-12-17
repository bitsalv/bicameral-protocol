"""Verify real daemon-mediated tool dispatch in a dedicated Krabb test home.

Requires an already running daemon, the official TUI and Ollama plugins, and
a test policy permitting bicameral_rules. Never modifies access policy.
"""
import json
import os
from pathlib import Path
import subprocess
import uuid

home = Path(os.environ["KRABB_HOME"])
name = "bicameral-native-" + uuid.uuid4().hex[:8]
result = subprocess.run(
    [os.environ["KRABB"], "tui", "--session", name, "--once",
     "Call bicameral_rules to read the action contract, then quote its first rule. Use the tool result."],
    capture_output=True, text=True, timeout=120, check=True,
)
sessions = []
for path in (home / "data/sessions/records").glob("*.json"):
    session = json.loads(path.read_text())
    if session["id"] == "tui-" + name:
        sessions.append(session)
assert len(sessions) == 1, "expected one retained test session"
messages = sessions[0]["messages"]
calls = [part for message in messages for part in message["content"]
         if part["kind"] == "tool_call" and part.get("name") == "bicameral_rules"]
results = [message for message in messages
           if message["role"] == "tool" and message.get("sender") == "bicameral_rules"
           and any("A reports the local observation" in part.get("text", "")
                   for part in message["content"])]
assert calls and results, messages
print(json.dumps({"NativeHostDispatchVerified": True, "Tool": "bicameral_rules",
                  "Calls": len(calls), "Results": len(results),
                  "Messages": messages}, indent=2))
