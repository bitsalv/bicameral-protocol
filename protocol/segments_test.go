package protocol

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestSegmentedSnapshotSurpassesLegacyLimit(t *testing.T) {
	b := signedSegmentedBundle(t, maxEvents+7)
	manifest := b.Manifest
	dir := t.TempDir()
	path := filepath.Join(dir, "mesh.json")
	s := NewPeerStore(dir, "")
	first := Bundle{Manifest: manifest, Events: b.Events[:maxEvents-1]}
	if err := s.save(path, first); err != nil {
		t.Fatal(err)
	}
	loaded, _, err := s.load(path)
	if err != nil {
		t.Fatal(err)
	}
	// A process may stop after persisting a segment but before publishing its index.
	staged := canonical(b.Events[maxEvents-segmentSize : maxEvents])
	orphan := filepath.Join(path+".segments", digest(staged)+".json")
	if err := saveSnapshot(orphan, staged); err != nil {
		t.Fatal(err)
	}
	stillCommitted, err := ReplaySnapshot(path)
	if err != nil || len(stillCommitted.Events) != maxEvents-1 {
		t.Fatal("restart exposed an uncommitted segment", len(stillCommitted.Events), err)
	}
	next, err := merge(loaded, b.Events[maxEvents-1:])
	if err != nil {
		t.Fatal(err)
	}
	if err := s.save(path, next); err != nil {
		t.Fatal(err)
	}
	reopened, state, err := s.load(path)
	if err != nil || len(reopened.Events) != len(b.Events) {
		t.Fatal(len(reopened.Events), err)
	}
	expected, err := Replay(b)
	if err != nil || !reflect.DeepEqual(expected, state) {
		t.Fatal("segmented replay diverged", err)
	}
	checkpoint, err := CreateBackupCheckpoint(path)
	if err != nil || checkpoint.Events != len(b.Events) || checkpoint.Heads["anna"] != b.Events[len(b.Events)-1].ID {
		t.Fatal("checkpoint did not preserve the verified segmented history", checkpoint, err)
	}
	files, err := os.ReadDir(path + ".segments")
	if err != nil || len(files) != len(b.Events)/segmentSize {
		t.Fatal(len(files), err)
	}
	corrupt := filepath.Join(path+".segments", files[0].Name())
	if err := os.WriteFile(corrupt, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.load(path); err == nil {
		t.Fatal("corrupt segment accepted")
	}
}

func signedSegmentedBundle(t testing.TB, entries int64) Bundle {
	t.Helper()
	pubA, keyA, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubB, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	manifest := Manifest{Version: SegmentedVersion, Seed: 42, PeriodMS: 45000, EpochUnixMS: 1,
		Members: []Member{{ID: "anna", Key: hex.EncodeToString(pubA)}, {ID: "bruno", Key: hex.EncodeToString(pubB)}},
		Edges:   [][2]string{{"anna", "bruno"}}}
	b := Bundle{Manifest: manifest}
	var previous string
	mind := manifest.ID()
	for i := int64(0); i < entries; i++ {
		e := Event{Mind: mind, Actor: "anna", Kind: "decision", Seq: i + 1, Beat: i, Prev: previous}
		e.Sign(keyA)
		previous = e.ID
		b.Events = append(b.Events, e)
	}
	return b
}

func BenchmarkSegmentedSnapshotLoad(b *testing.B) {
	path := filepath.Join(b.TempDir(), "mesh.json")
	store := NewPeerStore(filepath.Dir(path), "")
	if err := store.save(path, signedSegmentedBundle(b, segmentedEvents)); err != nil {
		b.Fatal(err)
	}
	for name, current := range map[string]Store{"warm": store, "verified-reopen": {}} {
		b.Run(name, func(b *testing.B) {
			if _, _, err := current.load(path); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, _, err := current.load(path); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkSegmentedSnapshotAppendAtLimit(b *testing.B) {
	bundle := signedSegmentedBundle(b, segmentedEvents)
	previous := Bundle{Manifest: bundle.Manifest, Events: bundle.Events[:segmentedEvents-1]}
	root := b.TempDir()
	store := NewPeerStore(root, "")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		path := filepath.Join(root, "mesh.json")
		if err := os.RemoveAll(path + ".segments"); err != nil {
			b.Fatal(err)
		}
		if err := store.save(path, previous); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		if err := store.save(path, bundle); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSegmentedPeerOffersWideCausalProof(t *testing.T) {
	var b Bundle
	readFixture(t, "wide-proof", &b)
	if _, err := Replay(b); err != nil {
		t.Fatal(err)
	}
	if _, err := shareAtomic(b, []string{"bruno"}, nil); err == nil {
		t.Fatal("default transport unexpectedly returned a wide dependency group")
	}
	batch, err := shareAtomicBudget(b, []string{"bruno"}, nil, true)
	if err != nil || len(batch.Events) != 66 || batch.Remaining != 0 {
		t.Fatal(len(batch.Events), err)
	}
	dir := t.TempDir()
	store := Store{Dir: dir}
	if err := store.save(filepath.Join(dir, "mesh.json"), Bundle{Manifest: b.Manifest}); err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(b.Manifest.EpochUnixMS + 2*b.Manifest.PeriodMS)
	if got, err := store.ApplyShared("mesh", batch.Events, []string{"bruno"}, false, now); err != nil || got != 66 {
		t.Fatal(got, err)
	}
}
