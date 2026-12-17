package protocol

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func readFixture(t *testing.T, name string, into any) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, into); err != nil {
		t.Fatal(err)
	}
}

func replayFixture(t *testing.T, name string) (Result, error) {
	t.Helper()
	var b Bundle
	readFixture(t, name, &b)
	return Replay(b)
}

func TestIndependentVectors(t *testing.T) {
	var ids struct{ Signal, Before, Published, After, Late, Newer string }
	readFixture(t, "ids", &ids)
	a, err := replayFixture(t, "base")
	if err != nil {
		t.Fatal(err)
	}
	b, err := replayFixture(t, "reordered")
	if err != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("replicas diverged: %v", err)
	}
	bruno := a.Inboxes["bruno"]
	if len(bruno) != 2 || len(a.Inboxes["carla"]) != 0 {
		t.Fatal(a.Inboxes)
	}
	if len(a.Voices[ids.Before].Scores) != 0 {
		t.Fatal("direct signal became part of the voice")
	}
	expected := []Score{{ids.Signal, 1}}
	if !reflect.DeepEqual(a.Voices[ids.After].Scores, expected) {
		t.Fatal(a.Voices[ids.After])
	}
	late, err := replayFixture(t, "late")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(late.Voices[ids.After], a.Voices[ids.After]) {
		t.Fatal("late event rewrote an existing voice")
	}
	if len(late.Voices[ids.Newer].Scores) != 2 {
		t.Fatal("later voice did not see both sources")
	}
	if !reflect.DeepEqual(late.Inboxes["carla"], []string{ids.Late}) {
		t.Fatal(late.Inboxes)
	}
}

func TestInvalidVectors(t *testing.T) {
	cases := map[string]string{
		"tampered":    "invalid ID or signature",
		"missing":     "missing dependency",
		"conflict":    "conflicting decisions",
		"private-cut": "ineligible voice event",
		"future-cut":  "ineligible voice event",
	}
	for fixture, want := range cases {
		t.Run(fixture, func(t *testing.T) {
			_, err := replayFixture(t, fixture)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("wanted %q, got %v", want, err)
			}
		})
	}
}

func TestSignedMetaweightCrossesActors(t *testing.T) {
	var ids struct{ Sprout, Adopt string }
	readFixture(t, "ids", &ids)
	state, err := replayFixture(t, "meta")
	if err != nil {
		t.Fatal(err)
	}
	sprout, adopt := state.Frames[ids.Sprout], state.Frames[ids.Adopt]
	if !sprout.Reflective || sprout.DissonanceBP != 6570 || state.Metaweights[ids.Sprout] != 3000 ||
		adopt.SensitivityBP != 5000 || adopt.Reflective {
		t.Fatalf("unexpected meta transfer: birth=%+v adoption=%+v meta=%d", sprout, adopt, state.Metaweights[ids.Sprout])
	}
}

func TestOptInSlowClock(t *testing.T) {
	var b Bundle
	readFixture(t, "base", &b)
	b.Events = nil
	oldID := b.Manifest.ID()
	b.Manifest.Version = SlowClockVersion
	if _, err := Replay(b); err == nil {
		t.Fatal("accepted the original period for the slow clock")
	}
	b.Manifest.PeriodMS *= 10
	r, err := Replay(b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Mind == oldID {
		t.Fatal("clock profiles share a mind ID")
	}
	closeMS := b.Manifest.EpochUnixMS + b.Manifest.PeriodMS
	before, err := localView(b, r, "anna", time.UnixMilli(closeMS-1))
	if err != nil || before.Beat != 0 || before.ClosesUnixMS != closeMS {
		t.Fatal(before, err)
	}
	after, err := localView(b, r, "anna", time.UnixMilli(closeMS))
	if err != nil || after.Beat != 1 {
		t.Fatal(after, err)
	}
}

func TestReflectionAndRecovery(t *testing.T) {
	var ids struct{ Dissent, Agreement []string }
	readFixture(t, "ids", &ids)
	result, err := replayFixture(t, "meta-recovery")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range append(ids.Dissent, ids.Agreement...) {
		score := []int{3000, 5100, 6570, 4599, 3219, 2253}[i]
		reflective := i >= 2 && i <= 4
		weight := 6000
		if reflective {
			weight /= 2
		}
		got := result.Frames[id]
		if got.DissonanceBP != score || got.Reflective != reflective || got.VoiceWeightBP != weight {
			t.Fatalf("step %d: %+v", i, got)
		}
	}
}

func TestShiftedActorCannotEmitEarly(t *testing.T) {
	var b Bundle
	readFixture(t, "base", &b)
	b.Events = nil
	b.Manifest.Version = PhaseShiftedVersion
	b.Manifest.PeriodMS *= 10
	replay, err := Replay(b)
	if err != nil {
		t.Fatal(err)
	}
	start := b.Manifest.EpochUnixMS
	if _, err := localView(b, replay, "bruno", time.UnixMilli(start)); err == nil {
		t.Fatal("shifted actor opened at the first actor's epoch")
	}
	shifted := actorEpoch(b.Manifest, "bruno")
	v, err := localView(b, replay, "bruno", time.UnixMilli(shifted))
	if err != nil || v.Beat != 0 || v.ClosesUnixMS != shifted+b.Manifest.PeriodMS {
		t.Fatal(v, err)
	}
	batch := []Event{{Actor: "bruno", Beat: 0}}
	if err := checkArrival(b.Manifest, batch, time.UnixMilli(shifted-1)); err == nil {
		t.Fatal("accepted a shifted event before its local opening")
	}
	if err := checkArrival(b.Manifest, batch, time.UnixMilli(shifted)); err != nil {
		t.Fatal(err)
	}
}

func TestOriginVoiceCountsIndependentSymbolsAndNotEchoes(t *testing.T) {
	l := ledger{voicePolicy: "origin",
		symbol: map[string]string{"echo1": "a", "echo2": "a", "echo3": "a", "report1": "b", "report2": "c"},
		result: Result{Symbols: map[string]string{"a": "west", "b": "east", "c": "east"}}}
	voice := l.voice("carla", 10, []string{"echo1", "echo2", "echo3", "report1", "report2"})
	want := []Score{{"b", 2}, {"a", 1}}
	if !reflect.DeepEqual(voice.Scores, want) {
		t.Fatal(voice.Scores)
	}
	if voiceAgeAllowed("recent", 40, 7) || !voiceAgeAllowed("recent", 40, 8) ||
		!voiceAgeAllowed("", 40, 7) || voiceAgeAllowed("origin", 40, 40) {
		t.Fatal("unexpected recency eligibility")
	}
}
