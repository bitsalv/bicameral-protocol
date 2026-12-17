package agents

import (
	"bicameral-protocol/protocol"
	"testing"
)

func TestPolicyUsesVoiceOnlyWhenStrongAndKnown(t *testing.T) {
	c := Context{Actor: "a", Target: "b", Observation: Observation{"east", 5100},
		View: protocol.AgentView{
			LocalView: protocol.LocalView{Inventory: []string{"heard"}, Voice: protocol.Voice{Scores: []protocol.Score{{Symbol: "west", Count: 1}}}},
			Frame:     protocol.AgentFrame{VoiceWeightBP: 6000},
			Labels:    map[string]string{"west": "west"}, Known: map[string]string{"heard": "west"},
		},
	}
	x, err := Choose(c)
	if err != nil || x.Reason != "collective-voice" || x.Intent.Learned != "heard" {
		t.Fatal(x, err)
	}
	c.Observation.ConfidenceBP = 8500
	x, err = Choose(c)
	if err != nil || x.Reason != "local-observation" || x.Intent.Label != "east" {
		t.Fatal(x, err)
	}
	c.Observation.ConfidenceBP = 1000
	c.View.Inventory = nil
	x, err = Choose(c)
	if err != nil || x.Reason != "uncertain-pass" || x.Intent.To != "" {
		t.Fatal(x, err)
	}
}

func TestModelPassDoesNotProposeMetaweightChange(t *testing.T) {
	c := Context{Actor: "a", Target: "b", Observation: Observation{"east", 9900},
		View: protocol.AgentView{
			LocalView: protocol.LocalView{Inventory: []string{"heard"}, Voice: protocol.Voice{Scores: []protocol.Score{{Symbol: "west", Count: 1}}}},
			Labels:    map[string]string{"east": "east"}, Known: map[string]string{"heard": "east"},
		},
	}
	base, err := Choose(c)
	if err != nil || base.Intent.Meta.Proposal == "" {
		t.Fatal(base, err)
	}
	options, _, err := ModelOptions(c)
	if err != nil {
		t.Fatal(err)
	}
	for letter, choice := range options {
		if choice.Intent.Meta.Proposal != "" {
			t.Fatalf("%s inherited a policy proposal", letter)
		}
	}
	if options["C"].Intent.To != "" || options["C"].Output != "" {
		t.Fatal(options["C"])
	}
}
