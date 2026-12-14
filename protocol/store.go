package protocol

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const storeLimit = 16 << 20

type Intent struct {
	Actor, Kind              string
	Beat                     int64
	Prev, To, Label, Learned string
	Cut                      []string
	Meta                     *MetaIntent
}

type LocalView struct {
	Inventory          []string
	Beat, ClosesUnixMS int64
	Prev               string
	Cut                []string
	Voice              Voice
	Decided            bool
}

// GenerateKey writes an Ed25519 seed to a new owner-only file and returns its
// public key. The caller chooses where to store the secret.
func GenerateKey(path string) (string, error) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	_, writeErr := fmt.Fprintln(f, hex.EncodeToString(private.Seed()))
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(path)
		if writeErr != nil {
			return "", writeErr
		}
		return "", closeErr
	}
	return hex.EncodeToString(public), nil
}

type Store struct{ Dir, KeyDir string }

func (s Store) Dispatch(args []string, stopped bool, now time.Time) (any, error) {
	if len(args) < 2 || !name.MatchString(args[1]) {
		return nil, fmt.Errorf("mesh init|view|emit|apply|share|event|ids|inbox|state NAME ...")
	}
	path := filepath.Join(s.Dir, args[1]+".json")
	op := args[0]
	if stopped && (op == "init" || op == "emit" || op == "apply") {
		return nil, fmt.Errorf("local replica paused")
	}
	if op == "init" {
		if len(args) != 3 {
			return nil, fmt.Errorf("mesh init NAME MANIFEST_JSON")
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("mesh already exists")
		}
		var m Manifest
		if err := decode([]byte(args[2]), &m); err != nil {
			return nil, err
		}
		b := Bundle{Manifest: m, Events: []Event{}}
		result, err := Replay(b)
		if err != nil {
			return nil, err
		}
		return map[string]string{"Mind": result.Mind}, s.save(path, b)
	}
	b, result, err := loadBundle(path)
	if err != nil {
		return nil, err
	}
	switch op {
	case "state":
		if len(args) == 2 {
			return result, nil
		}
	case "ids":
		if len(args) == 2 {
			return result.Events, nil
		}
	case "inbox":
		if len(args) == 3 {
			if inbox, ok := result.Inboxes[args[2]]; ok {
				return inbox, nil
			}
			return nil, fmt.Errorf("unknown actor")
		}
	case "view":
		if len(args) == 3 {
			return localView(b, result, args[2], now)
		}
	case "event":
		if len(args) == 3 {
			for _, e := range b.Events {
				if e.ID == args[2] {
					return e, nil
				}
			}
			return nil, fmt.Errorf("event not found")
		}
	case "share", "share-atomic":
		if len(args) == 3 || len(args) == 4 {
			var actors, have []string
			if err := decode([]byte(args[2]), &actors); err != nil {
				return nil, err
			}
			if len(args) == 4 {
				if err := decode([]byte(args[3]), &have); err != nil {
					return nil, err
				}
			}
			if op == "share-atomic" {
				return shareAtomic(b, actors, have)
			}
			return share(b, actors, have)
		}
	case "apply":
		if len(args) == 3 {
			var batch []Event
			if err := decode([]byte(args[2]), &batch); err != nil {
				return nil, err
			}
			if len(batch) < 1 || len(batch) > 64 {
				return nil, fmt.Errorf("apply requires 1 to 64 events")
			}
			age := now.UnixMilli() - b.Manifest.EpochUnixMS
			if age < 0 {
				return nil, fmt.Errorf("clock has not started")
			}
			current := age / b.Manifest.PeriodMS
			for _, e := range batch {
				if e.Beat > current {
					return nil, fmt.Errorf("future event must wait for its beat")
				}
			}
			// Validate all envelopes, including duplicates, before deduplicating.
			next, err := merge(b, batch)
			if err != nil {
				return nil, err
			}
			if len(next.Events) != len(b.Events) {
				if err := s.save(path, next); err != nil {
					return nil, err
				}
			}
			return len(next.Events) - len(b.Events), nil
		}
	case "emit":
		if len(args) == 3 {
			var intent Intent
			if err := decode([]byte(args[2]), &intent); err != nil {
				return nil, err
			}
			return s.emit(args[1], path, b, result, intent, now)
		}
	}
	return nil, fmt.Errorf("invalid mesh operation or argument count")
}

// ApplyShared admits an authenticated network batch only when each new
// envelope is relevant to a local actor or proves a relevant envelope.
func (s Store) ApplyShared(mesh string, batch []Event, actors []string, paused bool, now time.Time) (int, error) {
	if paused {
		return 0, fmt.Errorf("local replica paused")
	}
	if !name.MatchString(mesh) || len(batch) < 1 || len(batch) > 64 {
		return 0, fmt.Errorf("invalid shared batch")
	}
	path := filepath.Join(s.Dir, mesh+".json")
	b, r, err := loadBundle(path)
	if err != nil {
		return 0, err
	}
	age := now.UnixMilli() - b.Manifest.EpochUnixMS
	if age < 0 {
		return 0, fmt.Errorf("clock has not started")
	}
	for _, e := range batch {
		if e.Beat > age/b.Manifest.PeriodMS {
			return 0, fmt.Errorf("future event must wait for its beat")
		}
	}
	next, err := merge(b, batch)
	if err != nil {
		return 0, err
	}
	if len(next.Events) == len(b.Events) {
		return 0, nil
	}
	allowed, err := selectEvents(next, actors, nil)
	if err != nil {
		return 0, err
	}
	safe := map[string]bool{}
	for _, event := range allowed {
		safe[event.ID] = true
	}
	for _, id := range r.Events {
		safe[id] = true
	}
	for _, e := range batch {
		if !safe[e.ID] {
			return 0, fmt.Errorf("shared batch contains an unrelated event")
		}
	}
	return len(next.Events) - len(b.Events), s.save(path, next)
}

func decode(raw []byte, value any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		return err
	}
	var extra json.RawMessage
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected one JSON document")
	}
	return nil
}
func loadBundle(path string) (Bundle, Result, error) {
	var b Bundle
	f, err := os.Open(path)
	if err != nil {
		return b, Result{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, storeLimit+1))
	if err != nil {
		return b, Result{}, err
	}
	if len(raw) > storeLimit {
		return b, Result{}, fmt.Errorf("mesh snapshot too large")
	}
	if err = decode(raw, &b); err != nil {
		return b, Result{}, err
	}
	result, err := Replay(b)
	return b, result, err
}

func (s Store) save(path string, b Bundle) error {
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	if len(raw) > storeLimit {
		return fmt.Errorf("mesh snapshot too large")
	}
	if err = os.MkdirAll(s.Dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.Dir, ".mesh-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(raw)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func merge(b Bundle, batch []Event) (Bundle, error) {
	l, err := build(b.Manifest)
	if err != nil {
		return Bundle{}, err
	}
	for _, items := range [][]Event{b.Events, batch} {
		for _, e := range items {
			if err = l.add(e); err != nil {
				return Bundle{}, err
			}
			if len(l.events) > maxEvents {
				return Bundle{}, fmt.Errorf("mesh event limit reached")
			}
		}
	}
	ids := make([]string, 0, len(l.events))
	for id := range l.events {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	next := Bundle{Manifest: b.Manifest, Events: make([]Event, 0, len(ids))}
	for _, id := range ids {
		if err = l.visit(id); err != nil {
			return Bundle{}, err
		}
		next.Events = append(next.Events, l.events[id])
	}
	return next, nil
}

func (s Store) emit(mesh, path string, b Bundle, r Result, i Intent, now time.Time) (Event, error) {
	var zero Event
	if i.Kind != "signal" && i.Kind != "decision" {
		return zero, fmt.Errorf("invalid intent kind")
	}
	view, err := localView(b, r, i.Actor, now)
	if err != nil {
		return zero, err
	}
	// Compare-and-swap on the actor's sequence. An interrupted caller can
	// inspect the new head before retrying instead of signing a fork.
	if i.Prev != view.Prev {
		return zero, fmt.Errorf("stale actor head")
	}
	if i.Kind == "decision" && (i.Beat != view.Beat || view.Decided) {
		return zero, fmt.Errorf("beat closed or already decided")
	}
	if i.Kind == "signal" && len(i.Cut) > 0 {
		return zero, fmt.Errorf("direct signals cannot reference a voice")
	}
	key, err := s.key(mesh, i.Actor)
	if err != nil {
		return zero, err
	}
	seq := int64(1)
	for _, e := range b.Events {
		if e.ID == view.Prev {
			seq = e.Seq + 1
			break
		}
	}
	e := Event{Mind: r.Mind, Actor: i.Actor, Kind: i.Kind, Seq: seq, Beat: view.Beat, Prev: i.Prev,
		To: i.To, Label: i.Label, Learned: i.Learned, Cut: list(i.Cut), Meta: i.Meta}
	e.Sign(key)
	next, err := merge(b, []Event{e})
	if err != nil {
		return zero, err
	}
	if err = s.save(path, next); err != nil {
		return zero, err
	}
	return e, nil
}

func (s Store) key(mesh, actor string) (ed25519.PrivateKey, error) {
	if !name.MatchString(actor) {
		return nil, fmt.Errorf("invalid key identity")
	}
	path := filepath.Join(s.KeyDir, mesh, actor+".seed")
	meta, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("no local signing key for %s", actor)
	}
	if !meta.Mode().IsRegular() || meta.Mode().Perm() != 0600 || meta.Size() > 128 {
		return nil, fmt.Errorf("signing seed must be a regular 0600 file")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seed, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("invalid signing seed")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func localView(b Bundle, r Result, actor string, now time.Time) (LocalView, error) {
	if _, ok := r.Inboxes[actor]; !ok {
		return LocalView{}, fmt.Errorf("unknown actor")
	}
	age := now.UnixMilli() - b.Manifest.EpochUnixMS
	if age < 0 {
		return LocalView{}, fmt.Errorf("clock has not started")
	}
	n := age / b.Manifest.PeriodMS
	v := LocalView{Beat: n, ClosesUnixMS: b.Manifest.EpochUnixMS + (n+1)*b.Manifest.PeriodMS, Cut: []string{}}
	edges := map[string]bool{}
	for _, pair := range b.Manifest.Edges {
		if pair[0] == actor {
			edges[pair[1]] = true
		}
		if pair[1] == actor {
			edges[pair[0]] = true
		}
	}
	latest := int64(0)
	candidates := []Event{}
	for _, e := range b.Events {
		if e.Actor == actor {
			if e.Seq > latest {
				latest = e.Seq
				v.Prev = e.ID
			}
			if e.Kind == "decision" && e.Beat == n {
				v.Decided = true
			}
		}
		if e.Kind == "decision" && e.To != "" && e.Beat < n && edges[e.Actor] {
			candidates = append(candidates, e)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.Beat == b.Beat {
			return a.ID < b.ID
		}
		return a.Beat > b.Beat
	})
	for _, e := range candidates[:min(256, len(candidates))] {
		v.Cut = append(v.Cut, e.ID)
	}
	sort.Strings(v.Cut)
	l, err := build(b.Manifest)
	if err != nil {
		return LocalView{}, err
	}
	for _, e := range b.Events {
		if err = l.add(e); err != nil {
			return LocalView{}, err
		}
	}
	for _, id := range v.Cut {
		if err = l.visit(id); err != nil {
			return LocalView{}, err
		}
	}
	v.Voice = l.voice(actor, n, v.Cut)
	v.Inventory = inventory(b, actor, n)
	return v, nil
}
