package protocol

import (
	"bytes"
	"fmt"
	"path/filepath"
	"time"
)

// CommitNative resolves an interrupted local operation from the durable actor chain.
// The caller serializes access with other peer operations.
func (s Store) CommitNative(mesh string, intent Intent, stopped bool, now time.Time) (Event, bool, error) {
	if !name.MatchString(mesh) || (intent.Kind != "decision" && intent.Kind != "signal") {
		return Event{}, false, fmt.Errorf("invalid native intent")
	}
	path := filepath.Join(s.Dir, mesh+".json")
	b, state, err := s.load(path)
	if err != nil {
		return Event{}, false, err
	}
	for _, e := range b.Events {
		if e.Actor == intent.Actor && e.Kind == intent.Kind && e.Beat == intent.Beat &&
			(intent.Kind == "decision" || e.Prev == intent.Prev) {
			expected := Event{Mind: e.Mind, Actor: intent.Actor, Kind: intent.Kind, Seq: e.Seq,
				Beat: intent.Beat, Prev: intent.Prev, To: intent.To, Label: intent.Label,
				Learned: intent.Learned, Cut: intent.Cut, Meta: intent.Meta, Outcome: intent.Outcome}
			if bytes.Equal(e.body(), expected.body()) {
				return e, true, nil
			}
			return Event{}, false, fmt.Errorf("native intent already committed differently")
		}
	}
	if stopped {
		return Event{}, false, fmt.Errorf("local replica paused")
	}
	if intent.Kind == "signal" {
		view, err := localView(b, state, intent.Actor, now)
		if err != nil {
			return Event{}, false, err
		}
		if view.Beat != intent.Beat {
			return Event{}, false, fmt.Errorf("native signal window closed")
		}
	}
	e, err := s.emit(mesh, path, b, state, intent, now, time.Now)
	return e, false, err
}

// SaveNativeGrant uses the same atomic replacement as the peer ledger.
func (s Store) SaveNativeGrant(path string, raw []byte) error {
	if filepath.Dir(path) != filepath.Join(s.Dir, "native") || len(raw) > 256<<10 {
		return fmt.Errorf("invalid native grant storage")
	}
	return saveSnapshot(path, raw)
}
