"""Isolated global stop and wall clock tests. Stop the regular supervisor first."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time

root = Path.cwd()
krabb = os.environ.get("KRABB", "krabb")
result = {}
with tempfile.TemporaryDirectory() as d:
    base = Path(d)
    project = base / "project"
    project.mkdir()
    (project / "plugin").symlink_to(root / "plugin")
    (base / "control").mkdir()
    with subprocess.Popen([root / "bin/lab", "serve"], cwd=project, stdout=subprocess.PIPE) as p:
        try:
            assert p.stdout.readline().startswith(b"ready")
            for name in ("timeout", "stopped"):
                seconds = "1" if name == "timeout" else "90"
                subprocess.check_output([krabb, "bicameral", "run", name, "-calls=16",
                                         "-tokens=8208", "-seconds="+seconds])
                log = project / "runs" / (name+".jsonl")
                limit = time.monotonic()+95
                if name == "stopped":
                    while b'"Kind":"request"' not in log.read_bytes():
                        assert time.monotonic()<limit and log.stat().st_mode & 0o200
                        time.sleep(.005)
                    start = time.monotonic()
                    (base/"control"/"STOP").touch()
                while log.stat().st_mode & 0o200:
                    assert time.monotonic()<limit
                    time.sleep(.005)
                if name == "stopped":
                    result["stop_to_readonly_ms"] = round((time.monotonic()-start)*1000)
                receipt = json.loads(subprocess.check_output([root/"bin/lab","check",log]))
                assert receipt["Status"] == name, receipt
                result[name] = receipt
                if os.environ.get("EVIDENCE"):
                    with open(Path(os.environ["EVIDENCE"])/(name+".jsonl"),"xb") as f:
                        f.write(log.read_bytes())
            assert subprocess.run([krabb,"bicameral","run","blocked"], capture_output=True).returncode
        finally:
            p.terminate()
            p.wait(timeout=10)
print(json.dumps(result, indent=2))
