package main

import (
	"bicameral-protocol/agents"
	"bicameral-protocol/protocol"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var nativeSession = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,100}$`)

type nativeGrant struct {
	Session, Turn, Mesh, Actor, Target string
	Beat, ClosesUnixMS                 int64
	Observation                        agents.Observation
	ViewID, Choice                     string
	Options                            map[string]agents.Choice
	Weight                             int
	RequireJudgment                    bool
	FreezeAuthority                    bool
	Observed                           bool
	Judged                             bool
	PrivateOptions                     map[string]string
	Judgment                           string
	VoiceLabel                         string
	ProposalAttached                   bool
	Alternatives                       []string
	AlternativesOnly                   bool `json:",omitempty"`
	Signal                             *protocol.Intent
	Mission                            string
	EvaluatorKey                       string
	VoiceReliabilityBP                 int
	SourceReliabilityBP                map[string]int `json:",omitempty"`
	DispatchedUnixMS                   int64
	Task                               *agents.VerificationTask
	TaskSelected                       bool
	Outcome                            *sensorOutcome
	PreviousOutcome                    *sensorOutcome
}

func (n *node) native(args []string, now time.Time) (any, error) {
	op := args[0]
	if len(args) < 3 || !nativeSession.MatchString(args[2]) {
		return nil, fmt.Errorf("invalid native session")
	}
	mesh, session := args[1], args[2]
	digest := sha256.Sum256([]byte(session))
	path := filepath.Join(n.store.Dir, "native", hex.EncodeToString(digest[:])+".json")
	raw, err := os.ReadFile(path)
	var g nativeGrant
	save := func() error {
		data, err := json.Marshal(g)
		if err != nil {
			return err
		}
		return n.store.SaveNativeGrant(path, data)
	}
	if op == "native-grant" {
		if len(args) != 4 || !os.IsNotExist(err) || n.paused() {
			return nil, fmt.Errorf("native session unavailable")
		}
		var request struct {
			Actor, Target     string
			Beat              int64
			Observation       agents.Observation
			RequireJudgment   bool
			FreezeAuthority   bool
			InlineObservation bool
			Alternatives      []string
			AlternativesOnly  bool
			Mission           string
			EvaluatorKey      string
		}
		if err := json.Unmarshal([]byte(args[3]), &request); err != nil {
			return nil, err
		}
		if (request.Mission != "" && (!nativeSession.MatchString(request.Mission) || !request.RequireJudgment)) ||
			(request.EvaluatorKey != "" && (request.Mission == "" || len(request.EvaluatorKey) != 64)) {
			return nil, fmt.Errorf("verification requires a mission and private judgment")
		}
		if len(request.Alternatives) > 2 || len(request.Alternatives) > 0 && !request.RequireJudgment ||
			request.AlternativesOnly && len(request.Alternatives) == 0 {
			return nil, fmt.Errorf("invalid authorized alternatives")
		}
		seen := map[string]bool{}
		for _, label := range request.Alternatives {
			if seen[label] {
				return nil, fmt.Errorf("duplicate authorized alternative")
			}
			seen[label] = true
			if _, err := agents.Choose(agents.Context{Observation: agents.Observation{Label: label}}); err != nil {
				return nil, err
			}
		}
		result, err := n.store.Dispatch([]string{"agent-view", mesh, request.Actor}, false, now)
		if err != nil {
			return nil, err
		}
		view := result.(protocol.AgentView)
		if request.EvaluatorKey != "" && view.EvaluatorKey != "" && request.EvaluatorKey != view.EvaluatorKey {
			return nil, fmt.Errorf("verification evaluator does not match the manifest")
		}
		var previous *sensorOutcome
		reliability := 5000
		if request.Mission != "" {
			var err error
			previous, _, reliability, err = n.verificationHistory(mesh, request.Actor, request.Mission, request.EvaluatorKey, request.Beat, now)
			if err != nil {
				return nil, err
			}
		}
		if request.EvaluatorKey != "" && request.EvaluatorKey == view.EvaluatorKey {
			// A staged reading can inform deliberation. Its authority changes only
			// after a signed decision records it in the replicated journal.
			reliability = 5000
			if view.Frame.HasVerifiedReliability {
				reliability = protocol.CalibrateVoice(view.Frame.VerifiedReliabilityBP,
					view.Beat-view.Frame.LastOutcomeBeat, false, 0)
			}
		}
		if request.FreezeAuthority {
			previous, reliability = nil, 5000
		}
		if view.Beat != request.Beat || view.Decided {
			return nil, fmt.Errorf("decision slot unavailable")
		}
		if _, _, err := agents.ModelOptions(agents.Context{Actor: request.Actor, Target: request.Target,
			Observation: request.Observation, View: view}); err != nil {
			return nil, err
		}
		g = nativeGrant{Mesh: mesh, Session: session, Actor: request.Actor, Target: request.Target,
			Beat: view.Beat, ClosesUnixMS: view.ClosesUnixMS, Observation: request.Observation, RequireJudgment: request.RequireJudgment, FreezeAuthority: request.FreezeAuthority,
			Mission: request.Mission, PreviousOutcome: previous, EvaluatorKey: request.EvaluatorKey,
			VoiceReliabilityBP: reliability, Alternatives: request.Alternatives, AlternativesOnly: request.AlternativesOnly}
		if request.InlineObservation && request.RequireJudgment {
			g.Observed = true
			g.PrivateOptions = map[string]string{}
			if !g.AlternativesOnly {
				g.PrivateOptions[g.Observation.Label] = ""
			}
			for _, label := range g.Alternatives {
				g.PrivateOptions[label] = ""
			}

			for _, ref := range view.Inventory {
				label := view.Labels[view.Known[ref]]
				if reference, ok := g.PrivateOptions[label]; ok && reference == "" {
					g.PrivateOptions[label] = ref
				}
			}
		}
		return map[string]any{"beat": g.Beat, "closes_unix_ms": g.ClosesUnixMS}, save()
	}
	if op == "native-task" || op == "native-outcome" {
		if err != nil || len(raw) > 256<<10 || json.Unmarshal(raw, &g) != nil || g.Session != session || g.Mesh != mesh {
			return nil, fmt.Errorf("verification session unavailable")
		}
		return n.nativeTask(op, args, &g, now, save)
	}
	if err != nil || len(raw) > 256<<10 || json.Unmarshal(raw, &g) != nil ||
		g.Session != session || g.Mesh != mesh || len(args) < 4 || args[3] == "" ||
		len(args[3]) > 200 || (g.Turn != "" && g.Turn != args[3]) {
		return nil, fmt.Errorf("unauthorized native turn")
	}
	expired := now.UnixMilli() >= g.ClosesUnixMS
	switch op {
	case "native-observe":
		if len(args) != 4 || !g.RequireJudgment || expired || n.paused() || g.ViewID != "" || g.Choice != "" {
			return nil, fmt.Errorf("private observation unavailable")
		}
		if !g.Observed {
			result, err := n.store.Dispatch([]string{"agent-view", mesh, g.Actor}, false, now)
			if err != nil {
				return nil, err
			}
			view := result.(protocol.AgentView)
			if view.Beat != g.Beat || view.Decided {
				return nil, fmt.Errorf("decision slot unavailable")
			}
			g.PrivateOptions = map[string]string{}
			if !g.AlternativesOnly {
				g.PrivateOptions[g.Observation.Label] = ""
			}
			for _, label := range g.Alternatives {
				g.PrivateOptions[label] = ""
			}

			for _, ref := range view.Inventory {
				label := view.Labels[view.Known[ref]]
				if existing, allowed := g.PrivateOptions[label]; label != "" && existing == "" && (allowed || !g.AlternativesOnly) {
					g.PrivateOptions[label] = ref
				}
			}
			g.Turn, g.Observed = args[3], true
			if err := save(); err != nil {
				return nil, err
			}
		}
		labels := make([]string, 0, len(g.PrivateOptions))
		for label := range g.PrivateOptions {
			labels = append(labels, label)
		}
		sort.Strings(labels)
		previous := g.PreviousOutcome
		if g.FreezeAuthority {
			previous = nil
		}
		return map[string]any{"observation": g.Observation, "available_labels": labels, "empty_label_abstains": true, "previous_verification": previous}, nil
	case "native-deliberate":
		if len(args) != 5 {
			return nil, fmt.Errorf("private judgment unavailable")
		}
		if _, err := n.native(append([]string{"native-judge"}, args[1:]...), now); err != nil {
			return nil, err
		}
		return n.native(append([]string{"native-listen"}, args[1:4]...), now)
	case "native-judge":
		if len(args) != 5 || !g.Observed || expired || n.paused() || g.Choice != "" {
			return nil, fmt.Errorf("private judgment unavailable")
		}
		if _, ok := g.PrivateOptions[args[4]]; !ok && args[4] != "" {
			return nil, fmt.Errorf("unknown private judgment label")
		}
		if g.Judged && g.Judgment != args[4] {
			return nil, fmt.Errorf("private judgment already recorded")
		}
		if g.Judged {
			return map[string]any{"judgment_recorded": true}, nil
		}
		if g.ViewID != "" {
			return nil, fmt.Errorf("private judgment unavailable")
		}
		g.Judgment, g.Judged, g.Turn = args[4], true, args[3]
		return map[string]any{"judgment_recorded": true}, save()
	case "native-listen":
		if len(args) != 4 || expired || n.paused() || g.Choice != "" || (g.RequireJudgment && !g.Judged) {
			return nil, fmt.Errorf("native view unavailable")
		}
		if g.ViewID == "" {
			result, err := n.store.Dispatch([]string{"agent-view", mesh, g.Actor}, false, now)
			if err != nil {
				return nil, err
			}
			view := result.(protocol.AgentView)
			if view.Beat != g.Beat || view.Decided {
				return nil, fmt.Errorf("decision slot unavailable")
			}
			if g.FreezeAuthority {
				view.Frame.VoiceWeightBP = 6000
			}
			g.Options, g.Weight, err = agents.ModelOptions(agents.Context{Actor: g.Actor, Target: g.Target,
				Observation: g.Observation, View: view})
			if err != nil {
				return nil, err
			}
			for index, label := range g.Alternatives {
				id := string(rune('D' + index))
				g.Options[id] = agents.ReportLabel(g.Options["C"], g.Target, label, "llm-authorized", view)
			}
			if g.AlternativesOnly {
				delete(g.Options, "A")
				delete(g.Options, "B")
			}
			if !g.FreezeAuthority {
				g.SourceReliabilityBP = view.SourceReliabilityBP
			}
			g.VoiceLabel, g.ProposalAttached = "", false
			if len(view.Voice.Scores) > 0 {
				leading := view.Voice.Scores[0]
				g.VoiceLabel = view.Labels[leading.Symbol]
				ref := g.PrivateOptions[g.Judgment]
				sym := view.Known[ref]
				tied := len(view.Voice.Scores) > 1 && view.Voice.Scores[1].Count == leading.Count
				// Avoid treating distinct origins of an equivalent label as dissent.
				if sym != "" && !tied && (sym == leading.Symbol || g.Judgment != g.VoiceLabel || view.VoicePolicy == "origin") {
					for id, candidate := range g.Options {
						if id == "C" {
							continue
						}
						candidate.Intent.Meta = &protocol.MetaIntent{Inventory: view.Inventory, Proposal: ref}
						g.Options[id] = candidate
					}
					g.ProposalAttached = true
				}
			}
			var token [16]byte
			if _, err := rand.Read(token[:]); err != nil {
				return nil, err
			}
			g.ViewID, g.Turn = hex.EncodeToString(token[:]), args[3]
			if g.EvaluatorKey != "" && !g.FreezeAuthority {
				g.Weight = min(10000, g.Weight*g.VoiceReliabilityBP/5000)
			}
			if !g.FreezeAuthority && g.EvaluatorKey != "" && view.EvaluatorKey == g.EvaluatorKey && g.PreviousOutcome != nil &&
				g.PreviousOutcome.Attestation != nil {
				action := g.PreviousOutcome.Action
				result, err := n.store.Dispatch([]string{"outcome-applied", mesh, action}, false, now)
				if err != nil {
					return nil, err
				}
				if !result.(bool) {
					source, task, ok := strings.Cut(action, ":")
					if !ok {
						return nil, fmt.Errorf("invalid stored outcome action")
					}
					for id, choice := range g.Options {
						choice.Intent.Outcome = &protocol.OutcomeEvidence{Decision: source, Task: task,
							Attestation: *g.PreviousOutcome.Attestation}
						g.Options[id] = choice
					}
				}
			}
			g.Task = agents.ProposeVerification(g.Mission, g.Judgment, g.VoiceLabel, view)
			if g.Task != nil {
				_, pending, _, err := n.verificationHistory(mesh, g.Actor, g.Mission, g.EvaluatorKey, g.Beat, now)
				if err != nil {
					return nil, err
				}
				if pending {
					g.Task = nil
				}
			}
			if err := save(); err != nil {
				return nil, err
			}
		}
		options := make(map[string]string, len(g.Options))
		for id, candidate := range g.Options {
			options[id] = candidate.Output
		}
		reply := map[string]any{"view": g.ViewID, "beat": g.Beat, "closes_unix_ms": g.ClosesUnixMS,
			"observation": g.Observation, "voice_label": g.VoiceLabel, "voice_weight_bp": g.Weight, "choices": options,
			"judgment_eligible_on_publication": g.ProposalAttached, "verification_task": g.Task, "verified_voice_reliability_bp": g.VoiceReliabilityBP}
		if !g.FreezeAuthority && len(g.SourceReliabilityBP) > 0 {
			reply["source_reliability_bp"] = g.SourceReliabilityBP
		}
		return reply, nil
	case "native-verify":
		if len(args) != 6 || expired || n.paused() || g.Choice != "" || g.ViewID == "" ||
			g.ViewID != args[4] || g.Task == nil || g.Task.ID != args[5] {
			return nil, fmt.Errorf("verification is unavailable for this view")
		}
		g.TaskSelected = true
		return map[string]any{"staged": g.Task.ID}, save()
	case "native-signal":
		if g.AlternativesOnly {
			return nil, fmt.Errorf("signal unavailable for a restricted alternatives grant")
		}
		if len(args) != 4 || g.Turn == "" {
			return nil, fmt.Errorf("bind the native turn before signaling")
		}
		if g.Signal == nil {
			if expired || n.paused() {
				return nil, fmt.Errorf("native signal unavailable")
			}
			result, err := n.store.Dispatch([]string{"agent-view", mesh, g.Actor}, false, now)
			if err != nil {
				return nil, err
			}
			view := result.(protocol.AgentView)
			if view.Beat != g.Beat {
				return nil, fmt.Errorf("native signal window closed")
			}
			intent := protocol.Intent{Actor: g.Actor, To: g.Target, Kind: "signal", Beat: g.Beat,
				Prev: view.Prev, Label: g.Observation.Label}
			for _, ref := range view.Inventory {
				if view.Labels[view.Known[ref]] == intent.Label {
					intent.Learned, intent.Label = ref, ""
					break
				}
			}
			g.Signal = &intent
			if err := save(); err != nil {
				return nil, err
			}
		}
		event, existing, err := n.store.CommitNative(mesh, *g.Signal, n.paused() || expired, time.Now())
		if err != nil {
			return nil, err
		}
		return map[string]any{"event": event.ID, "existing": existing, "beat": event.Beat}, nil
	case "native-decide":
		if len(args) != 6 || g.ViewID == "" || args[4] != g.ViewID {
			return nil, fmt.Errorf("invalid native view")
		}
		choice, ok := g.Options[args[5]]
		if !ok || (g.Choice != "" && g.Choice != args[5]) {
			return nil, fmt.Errorf("invalid or conflicting native choice")
		}
		if g.Choice == "" {
			if expired || n.paused() {
				return nil, fmt.Errorf("native commit unavailable")
			}
			result, err := n.store.Dispatch([]string{"view", mesh, g.Actor}, false, now)
			if err != nil {
				return nil, err
			}
			if result.(protocol.LocalView).Prev != choice.Intent.Prev {
				g.ViewID, g.Options, g.Task, g.TaskSelected = "", nil, nil, false
				if err := save(); err != nil {
					return nil, err
				}
				return nil, fmt.Errorf("stale native view, listen again")
			}
			g.Choice = args[5]
			if err := save(); err != nil {
				return nil, err
			}
		}
		event, existing, err := n.store.CommitNative(mesh, choice.Intent, n.paused() || expired, time.Now())
		if err != nil {
			return nil, err
		}
		return map[string]any{"event": event.ID, "existing": existing, "beat": event.Beat}, nil
	default:
		return nil, fmt.Errorf("unknown native operation")
	}
}
