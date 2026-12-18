"""Verify restricted native IPC with separate Linux identities on an Alpine image."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

from docker_mesh import IMAGE, ROOT


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--colima-guest", action="store_true",
                        help="run directly in the disposable Colima Linux guest if Docker is unavailable")
    args = parser.parse_args()
    scratch = ROOT / ".docker-runtime"
    scratch.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=scratch) as territory:
        work = Path(territory)
        # Every guest identity must be able to execute the mounted binaries.
        work.chmod(0o755)
        if args.colima_guest:
            machine = subprocess.check_output(["colima", "ssh", "--", "uname", "-m"],
                                              timeout=12, text=True).strip()
            arch = {"aarch64": "arm64", "x86_64": "amd64"}[machine]
        else:
            arch = subprocess.check_output(["docker", "version", "--format", "{{.Server.Arch}}"],
                                           timeout=12, text=True).strip()
        env = dict(os.environ, GOOS="linux", GOARCH=arch, CGO_ENABLED="0")
        for target, name in (("scripts/testdata/native_boundary_linux.go", "boundary"),
                             ("./cmd/peer", "peer"), ("./plugin", "plugin")):
            subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-o", work/name, target],
                           cwd=ROOT, env=env, check=True, timeout=60)
        if args.colima_guest:
            command = ["colima", "ssh", "--", "sudo", work/"boundary", work/"peer", work/"plugin"]
        else:
            command = ["docker", "run", "--rm", "--network", "none", "--memory", "128m",
                       "--mount", f"type=bind,src={work},dst=/app,readonly",
                       "--user", "0:0", "--entrypoint", "/app/boundary", IMAGE, "/app/peer", "/app/plugin"]
        report = json.loads(subprocess.check_output(command, cwd=ROOT, timeout=70, text=True))
        envelope = work / "signed.json"
        envelope.write_text(json.dumps(report))
        subprocess.run(["node", ROOT/"scripts/verify_event.mjs", envelope],
                       check=True, capture_output=True, timeout=10)
        report["signed_decision_verified"] = True
        report["environment"] = "colima-linux-guest" if args.colima_guest else "alpine-container"
        print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()
