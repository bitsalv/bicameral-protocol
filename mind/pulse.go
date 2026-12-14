package mind

import "sort"

type Transition struct {
	Step       int
	From, To   string
	Reflective int
	Dissonance float64
}

type Pulse struct {
	Step               int
	Component          []string
	Phase              string
	Reflective, Cycles int
	Dissonance         float64
	Transitions        []Transition
}

func (s *State) component(actor string) []string {
	seen := map[string]bool{actor: true}
	members := []string{actor}
	for i := 0; i < len(members); i++ {
		for _, n := range s.Neighbors[members[i]] {
			if !seen[n] {
				members = append(members, n)
				seen[n] = true
			}
		}
	}
	sort.Strings(members)
	return members
}

func (s *State) pulse(actor string) Pulse {
	members := s.component(actor)
	p, found := s.Pulses[members[0]]
	if !found {
		p = Pulse{Component: members, Phase: "bicameral", Transitions: []Transition{}}
		s.measure(&p)
		// Older states provide a baseline only. Their transition history is unknown.
		switch {
		case 2*p.Reflective > len(members):
			p.Phase = "reflective"
		case p.Reflective > 0 || p.Dissonance >= 0.3:
			p.Phase = "dissonance"
		}
	}
	return p
}

func (s *State) measure(p *Pulse) {
	p.Step = len(s.Events)
	p.Reflective = 0
	p.Dissonance = 0
	for _, member := range p.Component {
		a := s.Agents[member]
		if a.Reflective {
			p.Reflective++
		}
		p.Dissonance += a.Dissonance
	}
	p.Dissonance /= float64(len(p.Component))
}

func (s *State) recordPulse(actor string, p Pulse) {
	before := p.Phase
	s.measure(&p)
	majority := 2*p.Reflective > len(p.Component)
	settled := p.Reflective == 0 && p.Dissonance <= 0.3
	switch {
	case majority:
		p.Phase = "reflective"
	case before == "reflective":
		p.Phase = "recomposition"
	case before == "recomposition" && settled:
		p.Phase = "bicameral"
		p.Cycles++
	case before == "recomposition":
		// Continue recovery until the active reflective agents have settled.
	case p.Reflective > 0 || p.Dissonance >= 0.3:
		p.Phase = "dissonance"
	default:
		p.Phase = "bicameral"
	}
	if before != p.Phase {
		p.Transitions = append(p.Transitions, Transition{p.Step, before, p.Phase, p.Reflective, p.Dissonance})
	}
	if s.Pulses == nil {
		s.Pulses = map[string]Pulse{}
	}
	s.Pulses[p.Component[0]] = p
}
