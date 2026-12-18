package protocol

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
)

const OutcomeVersion = "sensor-outcome/0.1"

type OutcomeAttestation struct {
	Action, Label  string
	ConfidenceBP   int
	MeasuredUnixMS int64
	Signature      string
}

func (a OutcomeAttestation) Body() []byte {
	return canonical([]any{OutcomeVersion, a.Action, a.Label, a.ConfidenceBP, a.MeasuredUnixMS})
}

func (a OutcomeAttestation) Verify(action, key string, earliest, latest int64) error {
	if a.Action != action || !name.MatchString(a.Label) || a.ConfidenceBP < 0 || a.ConfidenceBP > 10000 ||
		a.MeasuredUnixMS < earliest || a.MeasuredUnixMS > latest || !validHex(key, ed25519.PublicKeySize) ||
		!validHex(a.Signature, ed25519.SignatureSize) {
		return fmt.Errorf("invalid sensor attestation")
	}
	pub, _ := hex.DecodeString(key)
	sig, _ := hex.DecodeString(a.Signature)
	if !ed25519.Verify(pub, a.Body(), sig) {
		return fmt.Errorf("invalid evaluator signature")
	}
	return nil
}

// CalibrateVoice updates outcome reliability separately from inherited authority.
// Ten percent decay per unused beat moves reliability toward the neutral prior.
func CalibrateVoice(previous int, gap int64, correct bool, confidence int) int {
	const neutral = 5000
	offset := previous - neutral
	for gap > 0 && offset != 0 {
		offset = offset * 9 / 10
		gap--
	}
	desired := 0
	if correct {
		desired = 10000
	}
	current := neutral + offset
	return current + (desired-current)*confidence/40000
}

// SourceReliability is an observer's learned reliability for one evidence
// origin under this mind's configured evaluator.
type SourceReliability struct {
	ScoreBP         int
	LastOutcomeBeat int64
	Evaluations     int
}

func (l *ledger) calibrateSources(commit Event, historical Event, leader string, statement OutcomeAttestation) {
	origins := map[string]bool{}
	label := l.result.Symbols[leader]
	for _, ref := range historical.Cut {
		symbol := l.symbol[ref]
		if symbol == leader || l.voicePolicy == "origin" && l.result.Symbols[symbol] == label {
			origins[l.events[symbol].Actor] = true
		}
	}
	if len(origins) == 0 {
		return
	}
	if l.result.SourceReliability == nil {
		l.result.SourceReliability = map[string]map[string]SourceReliability{}
	}
	scores := l.result.SourceReliability[commit.Actor]
	if scores == nil {
		scores = map[string]SourceReliability{}
		l.result.SourceReliability[commit.Actor] = scores
	}
	for actor := range origins {
		prior, ok := scores[actor]
		if !ok {
			prior.ScoreBP = 5000
		}
		scores[actor] = SourceReliability{
			ScoreBP:         CalibrateVoice(prior.ScoreBP, commit.Beat-prior.LastOutcomeBeat, statement.Label == label, statement.ConfidenceBP),
			LastOutcomeBeat: commit.Beat,
			Evaluations:     prior.Evaluations + 1,
		}
	}
}

type OutcomeEvidence struct {
	Decision, Task string
	Attestation    OutcomeAttestation
}

func (l *ledger) applyOutcome(e Event, frame AgentFrame) (AgentFrame, error) {
	evidence := e.Outcome
	if evidence == nil {
		return frame, nil
	}
	if err := l.visit(evidence.Decision); err != nil {
		return frame, err
	}
	source := l.events[evidence.Decision]
	if source.Kind != "decision" || source.Actor != e.Actor || source.Beat >= e.Beat {
		return frame, fmt.Errorf("outcome must refer to an earlier decision of this actor")
	}
	voice := l.result.Voices[source.ID]
	if len(voice.Scores) == 0 || (len(voice.Scores) > 1 && voice.Scores[0].Count == voice.Scores[1].Count) {
		return frame, fmt.Errorf("outcome requires a decisive historical voice")
	}
	a := evidence.Attestation
	age := a.MeasuredUnixMS - actorEpoch(l.manifest, e.Actor)
	if age < 0 || age/l.manifest.PeriodMS < source.Beat || age/l.manifest.PeriodMS > e.Beat {
		return frame, fmt.Errorf("outcome time outside dependent beats")
	}
	if err := a.Verify(source.ID+":"+evidence.Task, l.manifest.EvaluatorKey, 0, maxSafe); err != nil {
		return frame, err
	}
	if l.outcomeActions[a.Action] || l.outcomeActions[source.ID] {
		return frame, fmt.Errorf("duplicate calibrated action")
	}
	l.outcomeActions[a.Action], l.outcomeActions[source.ID] = true, true
	if l.result.Outcomes == nil {
		l.result.Outcomes = map[string]string{}
	}
	l.result.Outcomes[a.Action] = e.ID
	previous := frame.VerifiedReliabilityBP
	if !frame.HasVerifiedReliability {
		previous = 5000
	}
	frame.VerifiedReliabilityBP = CalibrateVoice(previous, e.Beat-frame.LastOutcomeBeat,
		a.Label == l.result.Symbols[voice.Scores[0].Symbol], a.ConfidenceBP)
	frame.HasVerifiedReliability = true
	frame.LastOutcomeBeat = e.Beat
	l.calibrateSources(e, source, voice.Scores[0].Symbol, a)
	return frame, nil
}
