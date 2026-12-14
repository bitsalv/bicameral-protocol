"""Live isolated Alpine demo. Requires Docker Compose, Python 3 and OpenSSL."""

import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid

ROOT = Path(__file__).resolve().parents[1]
IMAGE = "bicameral-peer:local"


def compact(value):
    return json.dumps(value, separators=(",", ":"))


class Demo:
    def __init__(self, path):
        self.path = path
        self.project = "bicameral-" + uuid.uuid4().hex[:8]
        self.env = dict(os.environ, BICAMERAL_DEMO_DIR=str(path),
                        BICAMERAL_UID=str(os.getuid()), BICAMERAL_GID=str(os.getgid()),
                        BUILDX_CONFIG=str(path / "buildx"))

    def docker(self, *args, **kwargs):
        return subprocess.check_output(["docker", *args], cwd=ROOT, env=self.env,
                                       text=True, timeout=kwargs.get("timeout", 30)).strip()

    def compose(self, *args, **kwargs):
        return self.docker("compose", "-p", self.project, *args, **kwargs)

    def cli(self, peer, op, *args):
        raw = self.compose("exec", "-T", peer, "krabb-plugin-bicameral", "mesh", op, "demo", *args)
        return json.loads(raw)

    def wait(self, cond, seconds=25):
        expires = time.monotonic() + seconds
        while time.monotonic() < expires:
            try:
                result = cond()
                if result:
                    return result
            except subprocess.CalledProcessError:
                pass
            time.sleep(0.25)
        raise TimeoutError("peer state did not converge before the deadline")

    def emit(self, peer, actor, kind, meta=None, **intent):
        def attempt():
            view = self.cli(peer, "view", actor)
            if kind == "decision" and view["Decided"]:
                return None
            if meta is not None:
                intent["Meta"] = dict(Inventory=view["Inventory"], Proposal=meta)
            return self.cli(peer, "emit", compact(dict(
                Actor=actor, Kind=kind, Prev=view["Prev"], Beat=view["Beat"],
                Cut=view["Cut"] if kind == "decision" else [], **intent)))
        return self.wait(attempt)

    def configure(self):
        identities = {}
        for peer, actors in [
            ("left", ["anna", "bruno", "emma", "fabio"]),
            ("right", ["carla", "dario", "gina", "hugo"]),
        ]:
            conf = self.path / peer / "conf"
            conf.mkdir(parents=True)
            data = self.path / peer / "data" / "mesh-keys" / "demo"
            data.mkdir(parents=True)
            subprocess.run(
                ["openssl", "req", "-x509", "-newkey", "ed25519", "-nodes", "-days", "2",
                 "-subj", "/CN=" + peer, "-keyout", str(conf / "key.pem"), "-out", str(conf / "cert.pem")],
                check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
            )
            (conf / "key.pem").chmod(0o600)
            der = subprocess.check_output(["openssl", "x509", "-in", str(conf / "cert.pem"), "-outform", "DER"])
            identities[peer] = (actors, hashlib.sha256(der).hexdigest())
        keys = {}
        for peer, (actors, _) in identities.items():
            remote = "right" if peer == "left" else "left"
            remote_actors, fingerprint = identities[remote]
            conf = dict(Listen=":8443", Mesh="demo", Cert="/conf/cert.pem", Key="/conf/key.pem",
                        LocalActors=actors, Peers=[dict(URL=f"https://{remote}:8443",
                                                        Fingerprint=fingerprint, Actors=remote_actors)])
            (self.path / peer / "conf" / "network.json").write_text(json.dumps(conf))
            for actor in actors:
                keys[actor] = self.compose("run", "--rm", "--no-deps", "-T", peer, "keygen",
                                           "/data/mesh-keys/demo/" + actor + ".seed")
        return keys

    def execute(self):
        self.compose("build", "left", timeout=240)
        keys = self.configure()
        self.compose("up", "-d", "--no-build", timeout=60)
        manifest = dict(Version="bicameral/0.1", Seed=42, PeriodMS=4500,
                        EpochUnixMS=time.time_ns() // 1_000_000,
                        Members=[dict(ID=actor, Key=keys[actor]) for actor in sorted(keys)],
                        Edges=[["anna", "bruno"], ["anna", "carla"], ["carla", "dario"],
                               ["emma", "fabio"], ["gina", "hugo"]])
        for peer in ("left", "right"):
            self.wait(lambda: self.cli(peer, "init", compact(manifest)))
        right_id = self.compose("ps", "-q", "right")
        net = self.docker("network", "ls", "--filter", "label=com.docker.compose.project=" + self.project,
                          "--filter", "label=com.docker.compose.network=mesh", "--format", "{{.Name}}")
        assert net and "\n" not in net
        self.docker("network", "disconnect", net, right_id)

        private_l = self.emit("left", "emma", "signal", To="fabio", Label="local-l")
        private_r = self.emit("right", "gina", "signal", To="hugo", Label="local-r")
        direct = self.emit("left", "anna", "signal", To="bruno", Label="east")
        published = self.emit("left", "anna", "decision", To="bruno", Learned=direct["ID"])
        before = self.emit("right", "carla", "decision")
        own = self.emit("right", "dario", "signal", To="carla", Label="west")
        assert published["ID"] not in self.cli("right", "ids")

        self.docker("network", "connect", "--alias", "right", net, right_id)
        self.wait(lambda: published["ID"] in self.cli("right", "ids"))
        self.wait(lambda: bool(self.cli("right", "view", "carla")["Voice"]["Scores"]))
        after = self.emit("right", "carla", "decision", To="anna", Learned=own["ID"])
        self.wait(lambda: after["ID"] in self.cli("left", "ids"))

        # A third container holds no certificate. HTTPS must fail before sharing.
        unauthorized = subprocess.run(
            ["docker", "run", "--rm", "--network", net, "--entrypoint", "/bin/busybox",
             IMAGE, "wget", "--no-check-certificate", "--post-data", "{\"Have\":[]}", "-O", "-", "https://left:8443/v1/share"],
            env=self.env, capture_output=True, text=True, timeout=15,
        )
        assert unauthorized.returncode != 0 and not unauthorized.stdout
        tls_denials = [line for line in self.compose("logs", "left").splitlines()
                       if "client didn't provide a certificate" in line]
        assert tls_denials, "The server did not log a certificate rejection"
        left, right = [self.cli(peer, "state") for peer in ("left", "right")]
        assert private_l["ID"] not in right["Events"] and private_r["ID"] not in left["Events"]
        assert left["Voices"][before["ID"]]["Scores"] == []
        assert left["Voices"][after["ID"]] == right["Voices"][after["ID"]]
        assert [x["Symbol"] for x in left["Voices"][after["ID"]]["Scores"]] == [direct["ID"]]
        # Three consecutive dissenting decisions move Carla into reflection.
        self.emit("right", "carla", "decision", meta=own["ID"])
        self.emit("right", "carla", "decision", meta=own["ID"])
        sprout = self.emit("right", "carla", "decision", meta=own["ID"],
                           To="anna", Label="west-path")
        self.wait(lambda: sprout["ID"] in self.cli("left", "ids"))
        proof_left = self.cli("left", "state")
        proof_right = self.cli("right", "state")
        assert proof_left["Metaweights"][sprout["ID"]] == 3000
        assert proof_right["Metaweights"][sprout["ID"]] == 3000
        received = self.emit("left", "anna", "decision", meta="")
        assert self.cli("left", "state")["Frames"][received["ID"]]["SensitivityBP"] == 5250
        self.compose("restart", "right")
        self.wait(lambda: after["ID"] in self.cli("right", "ids"))
        return dict(Image=IMAGE, ContainerNetwork=net, NetworkDisconnection=True,
                    SignedWhileDisconnected=[published["ID"], before["ID"]],
                    ReconciledAfterReconnect=True, UncredentialedProbeRejected=True,
                    UncredentialedProbe=unauthorized.stderr.strip(), TLSRejection=tls_denials[-1],
                    StateAfterRestart=True, LeftOnly=private_l["ID"], RightOnly=private_r["ID"],
                    SharedVoice=left["Voices"][after["ID"]],
                    MetaweightOnBothPeers=3000, ReceiverSensitivityBP=5250,
                    SignedReflectiveBirth=sprout["ID"])


def main():
    scratch = ROOT / ".docker-runtime"
    scratch.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=scratch) as temp:
        demo = Demo(Path(temp))
        try:
            print(json.dumps(demo.execute(), indent=2))
        finally:
            demo.compose("down", "--volumes", "--remove-orphans", timeout=45)


if __name__ == "__main__":
    main()
