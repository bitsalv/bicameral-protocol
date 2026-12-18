package protocol

import (
	"reflect"
	"testing"
)

func TestCalibrationRaisesAndLowersReliability(t *testing.T) {
	raised := CalibrateVoice(5000, 0, true, 10000)
	lowered := CalibrateVoice(raised, 0, false, 10000)
	if raised != 6250 || lowered != 4688 {
		t.Fatalf("unexpected reliability %d then %d", raised, lowered)
	}
	if neutral := CalibrateVoice(lowered, 10000, false, 0); neutral != 5000 {
		t.Fatal(neutral)
	}
}

func TestReplicatedOutcomeReplaysAndSharesDependencies(t *testing.T) {
	var b Bundle
	readFixture(t, "calibration", &b)
	r, err := Replay(b)
	if err != nil {
		t.Fatal(err)
	}
	calibrated := b.Events[0]
	if frame := r.Frames[calibrated.ID]; !frame.HasVerifiedReliability || frame.VerifiedReliabilityBP != 3750 {
		t.Fatal(frame)
	}
	source := r.SourceReliability["anna"]
	if len(source) != 1 || source["bruno"] != (SourceReliability{ScoreBP: 3750, LastOutcomeBeat: calibrated.Beat, Evaluations: 1}) {
		t.Fatal("historical voice attribution", source)
	}
	shared, err := shareAtomic(b, []string{"anna"}, nil)
	if err != nil || len(shared.Events) != 3 {
		t.Fatal(shared, err)
	}
	r2, err := Replay(Bundle{Manifest: b.Manifest, Events: shared.Events})
	if err != nil || r2.Frames[calibrated.ID] != r.Frames[calibrated.ID] ||
		!reflect.DeepEqual(r2.SourceReliability, r.SourceReliability) {
		t.Fatal(r2, err)
	}
	for _, name := range []string{"calibration-invalid", "calibration-duplicate"} {
		if _, err := replayFixture(t, name); err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
}

func TestOutcomeEvidenceSeparatesTwoOrigins(t *testing.T) {
	result, err := replayFixture(t, "calibration-sources")
	if err != nil {
		t.Fatal(err)
	}
	scores := result.SourceReliability["anna"]
	if len(scores) != 2 || scores["bruno"] != (SourceReliability{3750, 2, 1}) ||
		scores["carla"] != (SourceReliability{6250, 4, 1}) {
		t.Fatal(scores)
	}
}
