package agents

import (
	"fmt"
	"regexp"

	"bicameral-protocol/protocol"
)

var label = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

type Observation struct {
	Label        string
	ConfidenceBP int
}

type Choice struct {
	Intent         protocol.Intent
	Output, Reason string
}

type Context struct {
	Actor, Target string
	Observation   Observation
	View          protocol.AgentView
}

// Choose compares explicit local evidence with the cited neighborhood voice.
// It only emits symbols the actor knows or a new symbol for its observation.
func Choose(c Context) (Choice, error) {
	o := c.Observation
	if !label.MatchString(o.Label) || o.ConfidenceBP < 0 || o.ConfidenceBP > 10000 {
		return Choice{}, fmt.Errorf("invalid observation")
	}
	i := protocol.Intent{Actor: c.Actor, Kind: "decision", Beat: c.View.Beat, Prev: c.View.Prev, Cut: c.View.Cut,
		Meta: &protocol.MetaIntent{Inventory: c.View.Inventory}}
	out := Choice{Intent: i, Reason: "uncertain-pass"}
	if o.ConfidenceBP >= 5000 {
		out.Output = o.Label
		out.Reason = "local-observation"
	}
	var localRef, topRef, topLabel string
	var topScore int
	scores := c.View.Voice.Scores
	if len(scores) > 0 {
		topLabel = c.View.Labels[scores[0].Symbol]
		weight := c.View.Frame.VoiceWeightBP
		var votes int
		for _, s := range scores {
			votes += s.Count
		}
		if votes > 0 {
			topScore = weight * scores[0].Count / votes
		}
	}
	for _, ref := range c.View.Inventory {
		symbol := c.View.Known[ref]
		if topRef == "" && len(scores) > 0 && (symbol == scores[0].Symbol || (c.View.VoicePolicy == "origin" && c.View.Labels[symbol] == topLabel)) {
			topRef = ref
		}
		if localRef == "" && c.View.Labels[symbol] == o.Label {
			localRef = ref
		}
	}
	if topScore > o.ConfidenceBP && topRef != "" && topLabel != "" {
		out.Output = topLabel
		out.Reason = "collective-voice"
	}
	if len(scores) > 0 && localRef != "" && o.ConfidenceBP >= 5000 {
		out.Intent.Meta.Proposal = localRef
	}
	switch {
	case out.Output == "":
	case out.Reason == "collective-voice":
		out.Intent.To, out.Intent.Learned = c.Target, topRef
	case localRef != "":
		out.Intent.To, out.Intent.Learned = c.Target, localRef
	default:
		out.Intent.To, out.Intent.Label = c.Target, o.Label
	}
	return out, nil
}
