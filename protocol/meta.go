package protocol

import (
	"fmt"
	"sort"
)

const defaultSensitivity = 6000
const maxInventory = 64

// MetaIntent commits to the exchange evidence used by a decision.
type MetaIntent struct {
	Inventory []string
	Proposal  string
}

type AgentFrame struct {
	SensitivityBP, VoiceWeightBP, DissonanceBP int
	Reflective                                 bool
	VerifiedReliabilityBP                      int   `json:",omitempty"`
	HasVerifiedReliability                     bool  `json:",omitempty"`
	LastOutcomeBeat                            int64 `json:",omitempty"`
}

func (l *ledger) ownsSymbol(e Event, id string) (string, error) {
	if err := l.visit(id); err != nil {
		return "", err
	}
	source := l.events[id]
	symbol := l.symbol[id]
	if symbol == "" || source.Beat > e.Beat || source.Actor != e.Actor && source.To != e.Actor {
		return "", fmt.Errorf("meta evidence is not an exchange known to its author")
	}
	return symbol, nil
}

func (l *ledger) frame(e Event) (AgentFrame, error) {
	f := AgentFrame{SensitivityBP: defaultSensitivity, VoiceWeightBP: defaultSensitivity}
	if parent, ok := l.result.Frames[e.Prev]; ok {
		f = parent
	}
	if e.Meta == nil {
		return l.applyOutcome(e, f)
	}
	if len(e.Meta.Inventory) > 0 {
		total := 0
		for _, id := range e.Meta.Inventory {
			symbol, err := l.ownsSymbol(e, id)
			if err != nil {
				return f, err
			}
			total += l.result.Metaweights[symbol]
		}
		f.SensitivityBP = total / len(e.Meta.Inventory)
	} else {
		f.SensitivityBP = defaultSensitivity
	}
	if e.Meta.Proposal != "" {
		proposal, err := l.ownsSymbol(e, e.Meta.Proposal)
		if err != nil {
			return f, err
		}
		voice := l.voice(e.Actor, e.Beat, e.Cut)
		if len(voice.Scores) == 0 {
			return f, fmt.Errorf("proposal requires a nonempty voice")
		}
		f.DissonanceBP = f.DissonanceBP * 7 / 10
		leader := voice.Scores[0].Symbol
		if leader != proposal && (l.voicePolicy != "origin" || l.result.Symbols[leader] != l.result.Symbols[proposal]) {
			f.DissonanceBP += 3000
		}
		if f.DissonanceBP >= 6000 {
			f.Reflective = true
		}
		if f.DissonanceBP <= 3000 {
			f.Reflective = false
		}
	}
	f.VoiceWeightBP = f.SensitivityBP
	if f.Reflective {
		f.VoiceWeightBP /= 2
	}
	return l.applyOutcome(e, f)
}

func validMeta(e Event) bool {
	if e.Meta == nil {
		return true
	}
	if e.Kind != "decision" || len(e.Meta.Inventory) > maxInventory ||
		e.Meta.Proposal != "" && !validHex(e.Meta.Proposal, 32) {
		return false
	}
	last := ""
	for _, id := range e.Meta.Inventory {
		if !validHex(id, 32) || id <= last {
			return false
		}
		last = id
	}
	return true
}

func inventory(b Bundle, actor string, beat int64) []string {
	var candidates []Event
	for _, e := range b.Events {
		if e.To != "" && e.Beat <= beat && (e.Actor == actor || e.To == actor) {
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
	ids := make([]string, 0, min(len(candidates), maxInventory))
	for _, e := range candidates[:min(maxInventory, len(candidates))] {
		ids = append(ids, e.ID)
	}
	sort.Strings(ids)
	return ids
}
