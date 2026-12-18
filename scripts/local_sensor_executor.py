"""Follow a local actor journal and sign fresh readings for committed recheck tasks.

The sensor fixture supplies independent readings indexed by beat. For deployment,
replace that fixture with a local sensor adapter outside the agent's tool policy.
"""
import argparse
import fcntl
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import tempfile
import time

from krabb_turn_timing import ROOT
from sensor_attestation import attest


def signed_ticket(receipts, evaluator_key, action, reading):
    stem = hashlib.sha256(action.encode()).hexdigest()
    ticket = receipts / (stem + ".json")
    lock_path = receipts / (stem + ".lock")
    fd = os.open(lock_path, os.O_CREAT | os.O_RDWR, 0o600)
    with os.fdopen(fd, "r+") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        if not ticket.exists():
            statement = attest(evaluator_key, action, reading)
            with tempfile.NamedTemporaryFile(mode="w", dir=receipts, prefix=".ticket-", delete=False) as file:
                pending = Path(file.name)
                try:
                    json.dump(statement, file)
                    file.write("\n")
                    file.flush()
                    os.fsync(file.fileno())
                    pending.replace(ticket)
                    directory = os.open(receipts, os.O_RDONLY)
                    try:
                        os.fsync(directory)
                    finally:
                        os.close(directory)
                finally:
                    pending.unlink(missing_ok=True)
        return ticket.read_text()


def read_rows(journal, seen):
    for line in journal.read_text().splitlines(keepends=True):
        if not line.endswith("\n"):
            continue
        row = json.loads(line)
        slot = (row["actor"], row["beat"])
        if slot not in seen:
            yield slot, row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--journal", type=Path, required=True)
    parser.add_argument("--sensor", type=Path, required=True)
    parser.add_argument("--evaluator-key", type=Path, required=True)
    parser.add_argument("--instance", required=True)
    parser.add_argument("--mesh", default="demo")
    parser.add_argument("--slots", type=int, required=True)
    parser.add_argument("--timeout", type=int, required=True)
    parser.add_argument("--receipts", type=Path, required=True)
    args = parser.parse_args()
    key_meta = args.evaluator_key.lstat()
    if not stat.S_ISREG(key_meta.st_mode) or stat.S_IMODE(key_meta.st_mode) != 0o600:
        parser.error("the evaluator key must be an owner-only regular file")
    readings = json.loads(args.sensor.read_text())
    args.receipts.mkdir(mode=0o700, parents=True, exist_ok=True)
    receipt_meta = args.receipts.lstat()
    if (not stat.S_ISDIR(receipt_meta.st_mode) or stat.S_IMODE(receipt_meta.st_mode) != 0o700
            or receipt_meta.st_uid != os.geteuid()):
        parser.error("the receipt directory must be owned by the executor with mode 0700")
    end = time.monotonic() + args.timeout
    seen = set()

    def call(op, *fields):
        env = dict(os.environ, BICAMERAL_INSTANCE=args.instance)
        return subprocess.run([ROOT / "plugin/bin/krabb-plugin-bicameral", "mesh",
                               op, args.mesh, *fields], env=env, text=True,
                              capture_output=True, timeout=10)

    while len(seen) < args.slots:
        if time.monotonic() >= end:
            raise TimeoutError("sensor executor ended before all expected slots")
        if not args.journal.is_file():
            time.sleep(.1)
            continue
        for slot, row in read_rows(args.journal, seen):
            if row["disposition"] not in ("published", "voluntary-pass"):
                seen.add(slot)
                continue
            session = row["session"]
            response = call("native-task", session)
            if response.returncode:
                if ("verification task is not committed" in response.stderr
                        or "verification task unavailable" in response.stderr):
                    seen.add(slot)
                    continue
                raise RuntimeError(response.stderr.strip())
            task = json.loads(response.stdout)
            action = task["action"]
            if task["task"]["Expected"] != "fresh-local-observation" or task["task"]["CostLimit"] != 1:
                raise ValueError("unexpected executor capability or cost")
            if task["outcome"] is None:
                ticket = signed_ticket(args.receipts, args.evaluator_key, action, readings[str(row["beat"])])
                result = call("native-outcome", session, action, ticket)
                result.check_returncode()
                print(result.stdout.strip(), flush=True)
            seen.add(slot)
        time.sleep(.1)


if __name__ == "__main__":
    main()
