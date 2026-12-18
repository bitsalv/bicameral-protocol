"""Recompute signed dissent and reflection from archived native decisions."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile

from krabb_turn_timing import ROOT


def summarize(trial_path, truth_path, replay):
    trial = json.loads(trial_path.read_text())
    truth = json.loads(truth_path.read_text())
    published = [slot["event"] for slot in trial["rows"] if "event" in slot]
    with tempfile.TemporaryDirectory(prefix="bicameral-report-frames-") as directory:
        bundle = Path(directory)/"bundle.json"
        bundle.write_text(json.dumps(dict(Manifest=trial["manifest"], Events=published+trial["dependencies"])))
        state = json.loads(subprocess.check_output([replay,bundle],text=True,timeout=10))
    results = []
    for actor in sorted({event["Actor"] for event in published}):
        rows = [event for event in published if event["Actor"]==actor]
        transitions = []
        previous = False
        previous_label = ""
        label_changes = 0
        agreements = 0
        disagreements = 0
        for event in sorted(rows,key=lambda event:event["Seq"]):
            if event["To"]:
                label = state["Symbols"][state["Emissions"][event["ID"]]]
                label_changes += bool(previous_label and previous_label != label)
                previous_label = label
            proposal = event.get("Meta", {}).get("Proposal")
            if proposal:
                own = state["Emissions"][proposal]
                leader = state["Voices"][event["ID"]]["Scores"][0]["Symbol"]
                agrees = (state["Symbols"][own] == state["Symbols"][leader]
                          if trial["manifest"].get("VoicePolicy") == "origin" else own == leader)
                agreements += agrees
                disagreements += not agrees
            frame = state["Frames"][event["ID"]]
            if frame["Reflective"] != previous:
                transitions.append(dict(beat=event["Beat"], entered=frame["Reflective"],
                                        dissonance_bp=frame["DissonanceBP"]))
                previous = frame["Reflective"]
        results.append(dict(actor=actor, signed_decisions=len(rows),
                            signed_proposals=agreements + disagreements,
                            agreements=agreements, disagreements=disagreements, published_label_changes=label_changes,
                            reflective_decisions=sum(state["Frames"][event["ID"]]["Reflective"] for event in rows),
                            transitions=transitions))
    return dict(seed=truth["seed"], scheduled=trial["scheduled"], actors=results)


if __name__=="__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("campaign",type=Path)
    parser.add_argument("--replay",type=Path,default=ROOT/"bin/protocol-replay")
    args = parser.parse_args()
    pairs = json.loads((args.campaign/"analysis-design.json").read_text())
    print(json.dumps([summarize(args.campaign/item["trial"],args.campaign/item["truth"],args.replay)
                      for item in pairs if item["arm"] in ("D","E","F")],indent=2))
