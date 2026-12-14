package protocol

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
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
