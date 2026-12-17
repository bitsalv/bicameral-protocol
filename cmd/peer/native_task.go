package main

import (
	"bicameral-protocol/agents"
	"bicameral-protocol/protocol"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type sensorOutcome struct {
	Action         string
	Observation    agents.Observation
	RecordedUnixMS int64
	Attestation    *protocol.OutcomeAttestation `json:",omitempty"`
}

// nativeTask is available to the local sensor executor through the operator socket.
func (n *node) nativeTask(op string, args []string, grant *nativeGrant, now time.Time, save func() error) (any, error) {
	if !grant.TaskSelected || grant.Task == nil || grant.Choice == "" {
		return nil, fmt.Errorf("verification task is not committed")
	}
	// Resolve the exact frozen decision. An unrelated local commit cannot authorize this task.
	choice := grant.Options[grant.Choice]
	event, existing, err := n.store.CommitNative(grant.Mesh, choice.Intent, true, now)
	if err != nil || !existing {
		return nil, fmt.Errorf("verification decision does not match the grant")
	}
	action := event.ID + ":" + grant.Task.ID
	if op == "native-task" && len(args) == 3 {
		if grant.DispatchedUnixMS == 0 {
			if n.paused() || now.UnixMilli() >= grant.Task.ExpiresUnixMS {
				return nil, fmt.Errorf("verification task unavailable")
			}
			grant.DispatchedUnixMS = now.UnixMilli()
			if err := save(); err != nil {
				return nil, err
			}
		}

		return map[string]any{"action": action, "task": grant.Task, "outcome": grant.Outcome}, nil
	}
	if op != "native-outcome" || len(args) != 5 || args[3] != action || n.paused() || grant.DispatchedUnixMS == 0 {
		return nil, fmt.Errorf("invalid verification outcome")
	}
	var observation agents.Observation
	var attestation *protocol.OutcomeAttestation
	if grant.EvaluatorKey != "" {
		attestation = new(protocol.OutcomeAttestation)
		if err := json.Unmarshal([]byte(args[4]), attestation); err != nil {
			return nil, err
		}
		if err := attestation.Verify(action, grant.EvaluatorKey, grant.DispatchedUnixMS, min(now.UnixMilli(), grant.Task.ExpiresUnixMS)); err != nil {
			return nil, err
		}
		observation = agents.Observation{Label: attestation.Label, ConfidenceBP: attestation.ConfidenceBP}
	} else if err := json.Unmarshal([]byte(args[4]), &observation); err != nil {
		return nil, err
	}
	if _, err := agents.Choose(agents.Context{Observation: observation}); err != nil {
		return nil, err
	}
	if grant.Outcome != nil {
		if grant.Outcome.Observation != observation ||
			(attestation != nil && (grant.Outcome.Attestation == nil || *grant.Outcome.Attestation != *attestation)) {
			return nil, fmt.Errorf("conflicting verification outcome")
		}
		return grant.Outcome, nil
	}
	if now.UnixMilli() >= grant.Task.ExpiresUnixMS {
		return nil, fmt.Errorf("verification task expired")
	}
	grant.Outcome = &sensorOutcome{Action: action, Observation: observation, RecordedUnixMS: now.UnixMilli(), Attestation: attestation}
	return grant.Outcome, save()
}

// verificationHistory supplies prior results and groups repeated triggers while
// a signed task for this local actor and mission is still pending.
func (n *node) verificationHistory(mesh, actor, mission, evaluator string, beat int64, now time.Time) (*sensorOutcome, bool, int, error) {
	dir := filepath.Join(n.store.Dir, "native")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, 5000, nil
	}
	if err != nil {
		return nil, false, 5000, err
	}
	var latest *sensorOutcome
	latestBeat := int64(-1)
	pending := false
	var verified []nativeGrant
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, false, 5000, err
		}
		var grant nativeGrant
		if len(raw) > 256<<10 || json.Unmarshal(raw, &grant) != nil {
			return nil, false, 5000, fmt.Errorf("invalid local verification record")
		}
		if grant.Mesh != mesh || grant.Actor != actor || grant.Mission != mission || grant.EvaluatorKey != evaluator || grant.Beat >= beat ||
			grant.Task == nil || !grant.TaskSelected || grant.Choice == "" {
			continue
		}
		if grant.Outcome != nil {
			if evaluator != "" && grant.Outcome.Attestation != nil &&
				grant.Outcome.Attestation.Verify(grant.Outcome.Action, evaluator, grant.DispatchedUnixMS,
					min(now.UnixMilli(), grant.Task.ExpiresUnixMS)) == nil {
				verified = append(verified, grant)
			}
			if grant.Beat > latestBeat && grant.Outcome.RecordedUnixMS <= now.UnixMilli() {
				latest, latestBeat = grant.Outcome, grant.Beat
			}
			continue
		}
		if now.UnixMilli() >= grant.Task.ExpiresUnixMS {
			continue
		}
		choice := grant.Options[grant.Choice]
		if _, existing, err := n.store.CommitNative(mesh, choice.Intent, true, now); err == nil && existing {
			pending = true
		}
	}
	sort.Slice(verified, func(i, j int) bool {
		if verified[i].Beat != verified[j].Beat {
			return verified[i].Beat < verified[j].Beat
		}
		return verified[i].Outcome.Action < verified[j].Outcome.Action
	})
	reliability := 5000
	var previousBeat int64
	seen := map[string]bool{}
	for _, grant := range verified {
		outcome := grant.Outcome
		if seen[outcome.Action] {
			continue
		}
		seen[outcome.Action] = true
		reliability = protocol.CalibrateVoice(reliability, grant.Beat-previousBeat,
			grant.VoiceLabel == outcome.Observation.Label, outcome.Observation.ConfidenceBP)
		previousBeat = grant.Beat
	}
	if len(seen) > 0 {
		reliability = protocol.CalibrateVoice(reliability, beat-previousBeat, false, 0)
	}
	return latest, pending, reliability, nil
}
