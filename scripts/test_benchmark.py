"""Regression checks for the benchmark's reproducible inputs and offline scoring."""
import sys
import unittest
import time
from pathlib import Path
from tempfile import TemporaryDirectory

from compare_native_trials import estimate
from native_trial_inputs import generate
from krabb_direct_baselines import capture_report
from run_native_campaign import balanced_order, run_block
from krabb_native_swarm import LocalSensors
from score_native_trial import score


class BenchmarkTests(unittest.TestCase):
    def test_seeded_pair_produces_the_same_private_observations(self):
        actors = ("anna", "bruno", "carla", "dario")
        first, truth = generate(31, 20, 2500, actors)
        second, _ = generate(31, 20, 2500, tuple(reversed(actors)))
        self.assertEqual(first, second)
        self.assertEqual(set(first), set(actors))
        self.assertEqual({len(values) for values in first.values()}, {20})
        self.assertEqual(truth["reversal"], 10)
        self.assertNotEqual(truth["states"][0], truth["states"][-1])

    def test_passes_and_misses_remain_in_accuracy_denominator(self):
        trial = dict(arm="A", manifest={"Members":[{"ID":"anna"}, {"ID":"bruno"}]}, rows=[
            dict(actor="anna", beat=0, disposition="published", answer="east"),
            dict(actor="bruno", beat=0, disposition="voluntary-pass"),
            dict(actor="anna", beat=1, disposition="published", answer="west"),
            dict(actor="bruno", beat=1, disposition="missed"),
        ])
        truth = dict(states=["east", "west"], reversal=1)
        result = score(trial, truth)
        self.assertEqual(result["balanced_accuracy"], .5)
        self.assertEqual(result["accuracy_given_publication"], 1)
        self.assertFalse(result["recovery_observed"])
        trial["rows"].append(trial["rows"][-1])
        with self.assertRaises(ValueError):
            score(trial, truth)

    def test_recovery_separates_onset_from_confirmation(self):
        members = [{"ID": "anna"}, {"ID": "bruno"}]
        truth = dict(states=["west", "east", "east", "east"], reversal=1)
        rows = [dict(actor=member["ID"], beat=beat, disposition="published", answer=label)
                for beat, label in enumerate(truth["states"]) for member in members]
        result = score(dict(arm="G", manifest={"Members": members}, rows=rows), truth)
        self.assertEqual(result["recovery_beats"], 1)
        self.assertEqual(result["recovery_confirmed_beats"], 3)

    def test_signed_report_follows_its_origin(self):
        source = dict(ID="one",Actor="anna",To="bruno",Beat=0,Label="east",Learned="")
        echo = dict(ID="two",Actor="bruno",To="anna",Beat=1,Label="",Learned="one")
        trial = dict(manifest={"Members":[{"ID":"anna"}, {"ID":"bruno"}]}, rows=[
            dict(actor="anna",beat=0,disposition="published",event=source),
            dict(actor="bruno",beat=0,disposition="missed"),
            dict(actor="anna",beat=1,disposition="missed"),
            dict(actor="bruno",beat=1,disposition="published",event=echo),
        ])
        result=score(trial,dict(states=["east","west"]))
        self.assertEqual(result["balanced_accuracy"],.25)

    def test_control_report_capture_uses_first_matching_timely_receipt(self):
        with TemporaryDirectory() as work:
            trace = Path(work) / "trace.ndjson"
            trace.write_text(
                '{"session":"tui-foreign","answer":"west","received_unix_ns":1000000}\n'
                '{"session":"tui-local","answer":"east","received_unix_ns":2000000}\n'
                '{"session":"tui-local","answer":"west","received_unix_ns":3000000}\n')
            self.assertEqual(capture_report(trace, "local", 4)["answer"],"east")
            self.assertIsNone(capture_report(trace,"local",2))
            self.assertIsNone(capture_report(trace, "local", 4, require_reveal=True))
            with trace.open("a") as out:
                out.write('{"session":"tui-local","method":"benchmark_reveal","answer":"east","received_unix_ns":4000000}\n'
                          '{"session":"tui-local","method":"benchmark_report","answer":"west","received_unix_ns":5000000}\n')
            self.assertEqual(capture_report(trace, "local", 6, require_reveal=True)["answer"],"west")

    def test_live_sensor_journal_waits_for_a_complete_local_record(self):
        with TemporaryDirectory() as work:
            journal = Path(work) / "sensor.ndjson"
            journal.write_bytes(b'{"beat":0,"observation":{"Label":"east","ConfidenceBP":9000}}')
            stream = LocalSensors(journal, 2, 50)
            deadline = time.time_ns() // 1_000_000 + 1000
            self.assertIsNone(stream.observation(0, deadline))
            with journal.open("ab") as output:
                output.write(b"\n")
            self.assertEqual(stream.observation(0, deadline),
                             dict(Label="east", ConfidenceBP=9000))

    def test_balanced_order_cycles_positions_without_reordering_the_design(self):
        orders=[balanced_order("FG",92,i) for i in range(4)]
        self.assertEqual(set(orders),{"FG","GF"})
        self.assertEqual(orders[0],orders[2])
        self.assertEqual(orders[1],orders[3])

    def test_campaign_timeout_reaches_a_detached_block(self):
        with TemporaryDirectory() as work:
            marker = Path(work) / "stopped"
            program = """import signal, sys, time
from pathlib import Path
def stop(signum, frame):
    Path(sys.argv[1]).write_text('interrupted')
    raise SystemExit(0)
signal.signal(signal.SIGINT, stop)
time.sleep(30)
"""
            with self.assertRaisesRegex(TimeoutError, "campaign wall budget"):
                run_block([sys.executable, "-c", program, marker], 1)
            self.assertEqual(marker.read_text(), "interrupted")

    def test_seed_based_intervals_do_not_use_slots_as_repeats(self):
        self.assertIsNone(estimate([.25],2026)["interval"])
        self.assertEqual(estimate([.25,.25],2026)["interval"],[.25,.25])


if __name__ == "__main__":
    unittest.main()
