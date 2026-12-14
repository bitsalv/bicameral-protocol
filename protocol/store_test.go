package protocol

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestStoreBatchIsAtomicAndDefersFuture(t *testing.T) {
	var b Bundle
	readFixture(t, "base", &b)
	store := Store{Dir: t.TempDir()}
	pack := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	start := time.UnixMilli(b.Manifest.EpochUnixMS)
	dispatch := func(now time.Time, args ...string) (any, error) { return store.Dispatch(args, false, now) }
	if _, err := dispatch(start, "init", "demo", pack(b.Manifest)); err != nil {
		t.Fatal(err)
	}
	if _, err := dispatch(start, "apply", "demo", pack(b.Events)); err == nil || !strings.Contains(err.Error(), "future") {
		t.Fatal("future batch", err)
	}
	end := start.Add(3 * time.Duration(b.Manifest.PeriodMS) * time.Millisecond)
	if _, err := dispatch(end, "apply", "demo", pack(b.Events[1:])); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatal("missing prerequisite", err)
	}
	pending, err := dispatch(end, "ids", "demo")
	if err != nil || len(pending.([]string)) != 0 {
		t.Fatal(pending, err)
	}
	if n, err := dispatch(end, "apply", "demo", pack(b.Events)); err != nil || n != 4 {
		t.Fatal(n, err)
	}
	corrupted := b.Events[0]
	corrupted.Label = "tampered"
	if _, err := dispatch(end, "apply", "demo", pack([]Event{corrupted})); err == nil {
		t.Fatal("tampered duplicate was accepted")
	}
	if n, err := dispatch(end, "apply", "demo", pack(b.Events)); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestAuthenticatedImportRejectsUnrelatedEvents(t *testing.T) {
	var b Bundle
	readFixture(t, "late", &b)
	store := Store{Dir: t.TempDir()}
	now := time.UnixMilli(b.Manifest.EpochUnixMS + 5*b.Manifest.PeriodMS)
	raw, _ := json.Marshal(b.Manifest)
	if _, err := store.Dispatch([]string{"init", "demo", string(raw)}, false, now); err != nil {
		t.Fatal(err)
	}
	// Carla has no direct interest in Anna's first message to Bruno.
	if _, err := store.ApplyShared("demo", b.Events[:1], []string{"carla"}, false, now); err == nil {
		t.Fatal("unrelated private signal admitted")
	}
	// Publishing that symbol makes its direct origin a required dependency.
	if n, err := store.ApplyShared("demo", []Event{b.Events[2], b.Events[0]}, []string{"carla"}, false, now); err != nil || n != 2 {
		t.Fatal(n, err)
	}
}
