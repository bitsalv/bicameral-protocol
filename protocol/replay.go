package protocol

import (
	"bicameral-protocol/wire"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
)

const Version = "bicameral/0.1"
const SlowClockVersion = "bicameral/0.1-slow"
const SegmentedVersion = "bicameral/0.1-segmented"
const PhaseShiftedVersion = "bicameral/0.1-staggered"
const maxEvents = 4096
const segmentedEvents = 8192

func eventLimit(m Manifest) int {
	if m.Version == SegmentedVersion {
		return segmentedEvents
	}
	return maxEvents
}

const maxSafe = 1<<53 - 1

var name = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

type Member struct{ ID, Key string }
type Manifest struct {
	Version                     string
	Seed, EpochUnixMS, PeriodMS int64
	Members                     []Member
	Edges                       [][2]string
	VoicePolicy                 string `json:",omitempty"`
	EvaluatorKey                string `json:",omitempty"`
}
type Event struct {
	Mind, Actor, Kind        string
	Seq, Beat                int64
	Prev, To, Label, Learned string
	Cut                      []string
	Meta                     *MetaIntent      `json:",omitempty"`
	Outcome                  *OutcomeEvidence `json:",omitempty"`
	ID, Signature            string
}
type Bundle struct {
	Manifest Manifest
	Events   []Event
}
type Result struct {
	Mind              string
	Events            []string
	Inboxes           map[string][]string
	Voices            map[string]Voice
	Symbols           map[string]string
	Emissions         map[string]string
	Metaweights       map[string]int
	Frames            map[string]AgentFrame
	Outcomes          map[string]string                       `json:",omitempty"`
	SourceReliability map[string]map[string]SourceReliability `json:",omitempty"`
}
type Voice struct {
	ID     string
	Scores []Score
}
type Score struct {
	Symbol string
	Count  int
}

func canonical(x any) []byte {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return b
}
func digest(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func validHex(s string, n int) bool {
	if len(s) != 2*n {
		return false
	}
	raw, err := hex.DecodeString(s)
	return err == nil && hex.EncodeToString(raw) == s
}
func list(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
func (m Manifest) ID() string {
	members := make([][2]string, len(m.Members))
	for i, a := range m.Members {
		members[i] = [2]string{a.ID, a.Key}
	}
	fields := []any{m.Version, m.Seed, m.EpochUnixMS, m.PeriodMS, members, m.Edges}
	if m.VoicePolicy != "" || m.EvaluatorKey != "" {
		fields = append(fields, m.VoicePolicy)
	}
	if m.EvaluatorKey != "" {
		fields = append(fields, m.EvaluatorKey)
	}
	return digest(canonical(fields))
}
func (e Event) body() []byte {
	body := []any{Version, e.Mind, e.Actor, e.Kind, e.Seq, e.Beat, e.Prev, e.To, e.Label, e.Learned, list(e.Cut)}
	if e.Meta != nil {
		body = append(body, []any{"meta/0.1", list(e.Meta.Inventory), e.Meta.Proposal})
	}
	if e.Outcome != nil {
		a := e.Outcome.Attestation
		body = append(body, []any{"outcome-evidence/0.1", e.Outcome.Decision, e.Outcome.Task, a.Action, a.Label, a.ConfidenceBP, a.MeasuredUnixMS, a.Signature})
	}
	return canonical(body)
}
func (e *Event) Sign(key ed25519.PrivateKey) {
	e.ID = digest(e.body())
	e.Signature = hex.EncodeToString(ed25519.Sign(key, e.body()))
}

type ledger struct {
	result         Result
	voicePolicy    string
	manifest       Manifest
	outcomeActions map[string]bool
	keys           map[string]ed25519.PublicKey
	edges          map[[2]string]bool
	events         map[string]Event
	visiting, done map[string]bool
	symbol         map[string]string
	sequences      map[string]string
	slots          map[string]string
}

func manifestPeriod(version string, seed int64) int64 {
	period := wire.PeriodMS(seed)
	switch version {
	case Version:
		return period
	case SlowClockVersion, SegmentedVersion, PhaseShiftedVersion:
		return period * 10
	default:
		return 0
	}
}

func build(m Manifest) (*ledger, error) {
	period := manifestPeriod(m.Version, m.Seed)
	if period == 0 || m.Seed < -maxSafe || m.Seed > maxSafe || m.EpochUnixMS <= 0 || m.EpochUnixMS > maxSafe || m.PeriodMS != period ||
		len(m.Members) < 2 || len(m.Members) > 64 || len(m.Edges) < 1 || len(m.Edges) > 256 {
		return nil, fmt.Errorf("invalid manifest fields")
	}
	if m.VoicePolicy != "" && (m.Version != SegmentedVersion ||
		(m.VoicePolicy != "recent" && m.VoicePolicy != "origin")) {
		return nil, fmt.Errorf("invalid voice policy")
	}
	if m.EvaluatorKey != "" && (m.Version != SegmentedVersion || !validHex(m.EvaluatorKey, ed25519.PublicKeySize)) {
		return nil, fmt.Errorf("invalid manifest evaluator key")
	}
	l := &ledger{
		manifest:       m,
		outcomeActions: map[string]bool{},
		voicePolicy:    m.VoicePolicy,
		result:         Result{Mind: m.ID(), Events: []string{}, Inboxes: map[string][]string{}, Voices: map[string]Voice{}, Symbols: map[string]string{}, Emissions: map[string]string{}, Metaweights: map[string]int{}, Frames: map[string]AgentFrame{}},
		keys:           map[string]ed25519.PublicKey{}, edges: map[[2]string]bool{}, events: map[string]Event{},
		visiting: map[string]bool{}, done: map[string]bool{}, symbol: map[string]string{}, sequences: map[string]string{}, slots: map[string]string{},
	}
	var prev string
	seen := map[string]bool{}
	for _, a := range m.Members {
		if !name.MatchString(a.ID) || a.ID <= prev || !validHex(a.Key, ed25519.PublicKeySize) || seen[a.Key] {
			return nil, fmt.Errorf("invalid, unsorted or shared member key")
		}
		k, _ := hex.DecodeString(a.Key)
		l.keys[a.ID] = k
		seen[a.Key] = true
		l.result.Inboxes[a.ID] = []string{}
		prev = a.ID
	}
	prev = ""
	for _, pair := range m.Edges {
		a, b := pair[0], pair[1]
		key := a + ":" + b
		if a >= b || key <= prev || l.keys[a] == nil || l.keys[b] == nil {
			return nil, fmt.Errorf("invalid or unsorted edge")
		}
		l.edges[pair] = true
		l.edges[[2]string{b, a}] = true
		prev = key
	}
	return l, nil
}

func (l *ledger) add(e Event) error {
	if e.Mind != l.result.Mind || l.keys[e.Actor] == nil || e.Seq < 1 || e.Seq > maxSafe || e.Beat < 0 || e.Beat > maxSafe ||
		len(e.Cut) > 256 || !validHex(e.ID, 32) || !validHex(e.Signature, 64) ||
		(e.Prev != "" && !validHex(e.Prev, 32)) || (e.Learned != "" && !validHex(e.Learned, 32)) {
		return fmt.Errorf("invalid envelope")
	}
	if e.Outcome != nil && (e.Kind != "decision" || l.manifest.EvaluatorKey == "" ||
		!validHex(e.Outcome.Decision, 32) || !validHex(e.Outcome.Task, 32)) {
		return fmt.Errorf("invalid outcome evidence envelope")
	}
	if !validMeta(e) {
		return fmt.Errorf("invalid meta envelope")
	}
	prev := ""
	for _, d := range e.Cut {
		if !validHex(d, 32) || d <= prev {
			return fmt.Errorf("cut must contain sorted unique event IDs")
		}
		prev = d
	}
	sig, _ := hex.DecodeString(e.Signature)
	if digest(e.body()) != e.ID || !ed25519.Verify(l.keys[e.Actor], e.body(), sig) {
		return fmt.Errorf("invalid ID or signature")
	}
	if _, ok := l.events[e.ID]; ok {
		return nil
	}
	switch e.Kind {
	case "signal":
		if len(e.Cut) != 0 || e.To == "" {
			return fmt.Errorf("signal requires a recipient and no cut")
		}
	case "decision":
		slot := fmt.Sprintf("%s:%d", e.Actor, e.Beat)
		if l.slots[slot] != "" {
			return fmt.Errorf("conflicting decisions in %s", slot)
		}
		l.slots[slot] = e.ID
	default:
		return fmt.Errorf("unknown event kind")
	}
	seq := fmt.Sprintf("%s:%d", e.Actor, e.Seq)
	if l.sequences[seq] != "" {
		return fmt.Errorf("conflicting events at %s", seq)
	}
	l.sequences[seq] = e.ID
	if e.To != "" {
		if !l.edges[[2]string{e.Actor, e.To}] {
			return fmt.Errorf("recipient is outside graph")
		}
		if (e.Label == "") == (e.Learned == "") || e.Label != "" && !name.MatchString(e.Label) {
			return fmt.Errorf("emission must coin a label or cite a learned symbol")
		}
	} else if e.Label != "" || e.Learned != "" {
		return fmt.Errorf("pass has no symbol")
	}
	l.events[e.ID] = e
	return nil
}

func (l *ledger) visit(id string) error {
	if l.done[id] {
		return nil
	}
	if l.visiting[id] {
		return fmt.Errorf("cyclic dependency")
	}
	e, ok := l.events[id]
	if !ok {
		return fmt.Errorf("missing dependency %s", id)
	}
	l.visiting[id] = true
	if e.Seq == 1 {
		if e.Prev != "" {
			return fmt.Errorf("first event cannot have a predecessor")
		}
	} else {
		if err := l.visit(e.Prev); err != nil {
			return err
		}
		parent := l.events[e.Prev]
		if parent.Actor != e.Actor || parent.Seq != e.Seq-1 || parent.Beat > e.Beat {
			return fmt.Errorf("invalid predecessor")
		}
	}
	for _, dep := range e.Cut {
		if err := l.visit(dep); err != nil {
			return err
		}
		source := l.events[dep]
		if source.Kind != "decision" || source.To == "" || !voiceAgeAllowed(l.voicePolicy, e.Beat, source.Beat) ||
			!l.edges[[2]string{e.Actor, source.Actor}] {
			return fmt.Errorf("ineligible voice event")
		}
	}
	frame, err := l.frame(e)
	if err != nil {
		return err
	}
	l.result.Frames[id] = frame
	if e.Learned != "" {
		if err := l.visit(e.Learned); err != nil {
			return err
		}
		source := l.events[e.Learned]
		if source.To == "" || source.Beat > e.Beat || source.Actor != e.Actor && source.To != e.Actor {
			return fmt.Errorf("symbol was not learned by sender")
		}
		l.symbol[id] = l.symbol[e.Learned]
	} else if e.Label != "" {
		l.symbol[id] = id
		l.result.Symbols[id] = e.Label
		l.result.Metaweights[id] = frame.VoiceWeightBP
	}
	if e.Kind == "decision" {
		l.result.Voices[id] = l.voice(e.Actor, e.Beat, e.Cut)
	}
	if e.To != "" {
		l.result.Inboxes[e.To] = append(l.result.Inboxes[e.To], id)
		l.result.Emissions[id] = l.symbol[id]
	}
	l.done[id] = true
	delete(l.visiting, id)
	return nil
}

func (l *ledger) voice(actor string, beat int64, cut []string) Voice {
	counts := map[string]int{}
	if l.voicePolicy == "origin" {
		// Count each independently created symbol once, then aggregate by its label.
		labels := map[string]string{}
		support := map[string]int{}
		origins := map[string]bool{}
		for _, dep := range cut {
			sym := l.symbol[dep]
			if origins[sym] {
				continue
			}
			origins[sym] = true
			label := l.result.Symbols[sym]
			support[label]++
			if current := labels[label]; current == "" || sym < current {
				labels[label] = sym
			}
		}
		for label, count := range support {
			counts[labels[label]] = count
		}
	} else {
		for _, dep := range cut {
			counts[l.symbol[dep]]++
		}
	}
	voice := Voice{ID: digest(canonical([]any{Version, l.result.Mind, actor, beat, list(cut)})), Scores: []Score{}}
	for symbol, n := range counts {
		voice.Scores = append(voice.Scores, Score{symbol, n})
	}
	sort.Slice(voice.Scores, func(i, j int) bool {
		a, b := voice.Scores[i], voice.Scores[j]
		if a.Count == b.Count {
			return a.Symbol < b.Symbol
		}
		return a.Count > b.Count
	})
	return voice
}

func Replay(b Bundle) (Result, error) {
	var empty Result
	if len(b.Events) > eventLimit(b.Manifest) {
		return empty, fmt.Errorf("too many event envelopes")
	}
	l, err := build(b.Manifest)
	if err != nil {
		return empty, err
	}
	for _, e := range b.Events {
		if err := l.add(e); err != nil {
			return empty, fmt.Errorf("event %s: %w", e.ID, err)
		}
	}
	for id := range l.events {
		l.result.Events = append(l.result.Events, id)
	}
	sort.Strings(l.result.Events)
	for _, id := range l.result.Events {
		if err := l.visit(id); err != nil {
			return empty, fmt.Errorf("replay %s: %w", id, err)
		}
	}
	for _, ids := range l.result.Inboxes {
		sort.Strings(ids)
	}
	return l.result, nil
}

func voiceAgeAllowed(policy string, beat, source int64) bool {
	return source < beat && (policy != "recent" || beat-source <= 32)
}
