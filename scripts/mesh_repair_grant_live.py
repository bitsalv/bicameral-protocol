"""Verify the approved patch boundary against a real signing peer."""
import json
from pathlib import Path
import subprocess
import tempfile
import time

from krabb_turn_timing import ROOT
from mesh_migration_live import peer


def main():
    with tempfile.TemporaryDirectory(prefix="bicameral-repair-grant-") as work:
        root = Path(work)
        executable = ROOT / "bin/bicameral-peer"
        keys = root / "mesh-keys" / "demo"
        keys.mkdir(parents=True, mode=0o700)
        members = [dict(ID=actor, Key=subprocess.check_output(
            [executable, "keygen", keys / (actor + ".seed")], text=True, timeout=10).strip())
            for actor in ("anna", "bruno")]
        manifest = dict(Version="bicameral/0.1-slow", Seed=5, PeriodMS=50000,
                        EpochUnixMS=time.time_ns() // 1_000_000, Members=members,
                        Edges=[["anna","bruno"]])
        with peer(executable, root) as call:
            call("init", "demo", json.dumps(manifest))
            events = []
            for actor, neighbor, inline, chosen in (
                    ("anna", "bruno", True, "D"), ("bruno", "anna", False, "C")):
                session = "repair-" + actor
                grant = dict(Actor=actor, Target=neighbor, Beat=0, RequireJudgment=True,
                             InlineObservation=inline, AlternativesOnly=True,
                             Alternatives=["patch-one","patch-two"],
                             Observation=dict(Label="repair", ConfidenceBP=9900))
                call("native-grant", "demo", session, json.dumps(grant))
                args = ["demo", session, "turn"]
                if not inline:
                    observation = call("native-observe", *args)
                    assert observation["available_labels"] == ["patch-one", "patch-two"]
                assert "unknown private judgment" in call("native-deliberate", *args, "repair", error=True)
                offer = call("native-deliberate", *args, "patch-one")
                assert set(offer["choices"]) == {"C","D","E"}
                before = call("ids", "demo")
                for invalid in ("A","B"):
                    assert "invalid or conflicting" in call("native-decide", *args, offer["view"],
                                                           invalid, error=True)
                assert "signal unavailable" in call("native-signal", *args, error=True)
                assert call("ids", "demo") == before
                receipt = call("native-decide", *args, offer["view"], chosen)
                event = call("event", "demo", receipt["event"])
                assert event["Label"] == ("patch-one" if chosen == "D" else "")
                assert event["To"] == (neighbor if chosen == "D" else "")
                evidence = root / "signed.json"
                evidence.write_text(json.dumps(dict(Manifest=manifest, Event=event)))
                subprocess.run(["node", ROOT/"scripts/verify_event.mjs", evidence],
                               check=True, capture_output=True, timeout=10)
                events.append(event["ID"])
            assert set(call("ids","demo")) == set(events)
            print(json.dumps(dict(denied_generic_observation=True, denied_copy_choice=True,
                                  denied_out_of_scope_signal=True, denied_writes_preserved_journal=True,
                                  inline_and_explicit_observation_checked=True,
                                  independent_signature_checks=2, approved_patch=events[0],
                                  signed_pass=events[1]), indent=2))


if __name__=="__main__":
    main()
