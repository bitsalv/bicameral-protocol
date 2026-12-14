package mind

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var id = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

type Symbol struct {
	ID, Label, Founder string
	Metaweight         float64
}
type Event struct {
	Step                                        int
	Kind, Request, Actor, Target, Input, Symbol string
	Beat                                        int64  `json:",omitempty"`
	Proposal                                    string `json:",omitempty"`
}
type Agent struct {
	Prior, Dissonance float64
	Reflective        bool
	Inventory         map[string]int
}
type State struct {
	Version   int
	Neighbors map[string][]string
	Symbols   map[string]Symbol
	Agents    map[string]*Agent
	Events    []Event
	Clock     *Clock           `json:",omitempty"`
	Pulses    map[string]Pulse `json:",omitempty"`
}
type Signal struct {
	Symbol Symbol
	Score  float64
}
type Voice struct {
	Step                                 int
	Agent, Phase                         string
	Sensitivity, VoiceWeight, Dissonance float64
	Signals                              []Signal
}

// Dispatch is serialized by the supervisor and serves operator-authorized clients.
func Dispatch(dir string, args []string, stopped bool) (any, error) {
	if len(args) < 2 || !id.MatchString(args[1]) {
		return nil, fmt.Errorf("mind create|listen|hear|say|signal|reflect|turn|pulse|beat|decide MIND ...")
	}
	path := filepath.Join(dir, args[1]+".json")
	if args[0] == "create" {
		if stopped {
			return nil, fmt.Errorf("global STOP")
		}
		if len(args) != 3 && len(args) != 4 {
			return nil, fmt.Errorf("mind create MIND A:B,B:C [SEED]")
		}
		var clock *Clock
		if len(args) == 4 {
			seed, err := strconv.ParseInt(args[3], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid clock seed")
			}
			c := makeClock(seed, time.Now())
			clock = &c
		}
		return create(dir, path, args[2], clock)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s State
	if err = json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	if s.Version != 1 || s.Agents == nil || s.Symbols == nil || s.Neighbors == nil {
		return nil, fmt.Errorf("invalid mind state")
	}
	if len(args) < 3 || s.Agents[args[2]] == nil {
		return nil, fmt.Errorf("unknown agent")
	}
	actor := args[2]
	switch args[0] {
	case "beat":
		if len(args) != 3 {
			return nil, fmt.Errorf("mind beat MIND AGENT")
		}
		return s.beat(actor, time.Now())
	case "pulse":
		if len(args) != 3 {
			return nil, fmt.Errorf("mind pulse MIND AGENT")
		}
		return s.pulse(actor), nil
	case "listen":
		if len(args) != 3 {
			return nil, fmt.Errorf("mind listen MIND AGENT")
		}
		return s.listen(actor), nil
	case "hear":
		if len(args) != 3 {
			return nil, fmt.Errorf("mind hear MIND AGENT")
		}
		messages := []Event{}
		for _, e := range s.Events {
			if e.emits() && e.Target == actor {
				messages = append(messages, e)
			}
		}
		return messages, nil
	case "say", "signal", "reflect", "turn", "decide":
		if stopped {
			return nil, fmt.Errorf("global STOP")
		}
		e := Event{Step: len(s.Events) + 1, Kind: args[0], Actor: actor}
		if e.Kind == "decide" {
			decision, err := parseDecision(actor, args)
			if err != nil {
				return nil, err
			}
			decision.Step = e.Step
			e = decision
		} else {
			if s.Clock != nil && e.Kind != "signal" {
				return nil, fmt.Errorf("use mind signal for direct messages or mind decide for collective decisions")
			}
			size := 5
			if e.emits() {
				size = 6
			}
			if e.Kind == "turn" {
				size = 7
			}
			if len(args) != size || !id.MatchString(args[size-1]) {
				return nil, fmt.Errorf("mind say|signal MIND FROM TO SYMBOL REQUEST | mind reflect MIND AGENT PROPOSAL REQUEST | mind turn MIND FROM TO PROPOSAL SYMBOL REQUEST")
			}
			e.Input, e.Request = args[size-2], args[size-1]
			if e.emits() {
				e.Target = args[3]
			}
			if e.Kind == "turn" {
				e.Proposal = args[4]
			}
		}
		for _, old := range s.Events {
			if old.Actor == actor && old.Request == e.Request {
				if old.Kind != e.Kind || old.Target != e.Target || old.Input != e.Input || old.Proposal != e.Proposal || old.Beat != e.Beat {
					return nil, fmt.Errorf("request ID reused with different input")
				}
				return old, nil
			}
		}
		if e.Kind == "decide" {
			beat, err := s.beat(actor, time.Now())
			if err != nil {
				return nil, err
			}
			if e.Beat != beat.Number {
				return nil, fmt.Errorf("beat closed or not open: current %d", beat.Number)
			}
			if beat.Decided {
				return nil, fmt.Errorf("agent already decided on this beat")
			}
		}
		if len(s.Events) >= 1024 {
			return nil, fmt.Errorf("mind event limit reached")
		}
		prior := s.pulse(actor)
		if err := s.apply(&e); err != nil {
			return nil, err
		}
		s.Events = append(s.Events, e)
		if e.Kind != "signal" {
			s.recordPulse(actor, prior)
		}
		return e, save(dir, path, &s)
	}
	return nil, fmt.Errorf("unknown mind operation")
}

func create(dir, path, edges string, clock *Clock) (any, error) {
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("mind already exists")
	}
	s := State{Version: 1, Clock: clock, Neighbors: map[string][]string{}, Symbols: map[string]Symbol{}, Agents: map[string]*Agent{}}
	links := strings.Split(edges, ",")
	if len(links) > 64 {
		return nil, fmt.Errorf("too many edges")
	}
	for _, edge := range links {
		a, b, ok := strings.Cut(edge, ":")
		if !ok || a == b || !id.MatchString(a) || !id.MatchString(b) || s.adjacent(a, b) {
			return nil, fmt.Errorf("invalid or duplicate edge %q", edge)
		}
		s.Neighbors[a] = append(s.Neighbors[a], b)
		s.Neighbors[b] = append(s.Neighbors[b], a)
		for _, name := range []string{a, b} {
			if s.Agents[name] == nil {
				s.Agents[name] = &Agent{Prior: 0.6, Inventory: map[string]int{}}
			}
		}
	}
	if clock != nil {
		return map[string]any{"Neighbors": s.Neighbors, "Clock": clock}, save(dir, path, &s)
	}
	return s.Neighbors, save(dir, path, &s)
}
func save(dir, path string, s *State) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".mind-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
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
func (s *State) adjacent(a, b string) bool {
	for _, n := range s.Neighbors[a] {
		if n == b {
			return true
		}
	}
	return false
}
func (s *State) sensitivity(name string) float64 {
	var total float64
	count := 0
	for _, e := range s.Events {
		if e.emits() && (e.Actor == name || e.Target == name) {
			total += s.Symbols[e.Symbol].Metaweight
			count++
		}
	}
	if count == 0 {
		return s.Agents[name].Prior
	}
	return total / float64(count)
}
func (s *State) listen(name string) Voice {
	a := s.Agents[name]
	v := Voice{Step: len(s.Events), Agent: name, Sensitivity: s.sensitivity(name), Dissonance: a.Dissonance, Phase: "bicameral", Signals: []Signal{}}
	v.VoiceWeight = v.Sensitivity
	if a.Reflective {
		v.Phase = "reflective"
		v.VoiceWeight *= 0.5
	}
	scores := map[string]float64{}
	total := 0.
	age := 0
	for _, e := range s.Events {
		if e.Kind != "signal" {
			age++
		}
	}
	for _, e := range s.Events {
		if e.Kind == "signal" {
			continue
		}
		age--
		if e.emits() && s.adjacent(name, e.Actor) {
			w := math.Exp(-float64(age) / 24)
			total += w
			scores[e.Symbol] += w
		}
	}
	for key, w := range scores {
		v.Signals = append(v.Signals, Signal{s.Symbols[key], w / total})
	}
	sort.Slice(v.Signals, func(i, j int) bool {
		a, b := v.Signals[i], v.Signals[j]
		if a.Score == b.Score {
			return a.Symbol.ID < b.Symbol.ID
		}
		return a.Score > b.Score
	})
	return v
}
func (e Event) emits() bool {
	return e.Kind == "signal" || e.Kind == "say" || e.Kind == "turn" || (e.Kind == "decide" && e.Target != "")
}

func (s *State) reflect(actor, proposal string) error {
	a := s.Agents[actor]
	if a.Inventory[proposal] == 0 {
		return fmt.Errorf("proposal must be a known symbol")
	}
	v := s.listen(actor)
	if len(v.Signals) == 0 {
		return fmt.Errorf("no voice to compare")
	}
	conflict := 0.
	if v.Signals[0].Symbol.ID != proposal {
		conflict = 1
	}
	a.Dissonance = 0.7*a.Dissonance + 0.3*conflict
	if a.Dissonance >= 0.6 {
		a.Reflective = true
	}
	if a.Dissonance <= 0.3 {
		a.Reflective = false
	}
	return nil
}

func (s *State) apply(e *Event) error {
	if e.Kind == "reflect" {
		return s.reflect(e.Actor, e.Input)
	}
	if e.Kind == "turn" || (e.Kind == "decide" && e.Proposal != "" && e.Proposal != "-") {
		if err := s.reflect(e.Actor, e.Proposal); err != nil {
			return err
		}
	}
	if !e.emits() {
		return nil
	}
	a := s.Agents[e.Actor]
	if !s.adjacent(e.Actor, e.Target) {
		return fmt.Errorf("target is outside the graph neighborhood")
	}
	if label, found := strings.CutPrefix(e.Input, "new:"); found {
		if !id.MatchString(label) {
			return fmt.Errorf("invalid symbol label")
		}
		e.Symbol = fmt.Sprintf("s-%d", e.Step)
		s.Symbols[e.Symbol] = Symbol{e.Symbol, label, e.Actor, s.listen(e.Actor).VoiceWeight}
	} else {
		if a.Inventory[e.Input] == 0 {
			return fmt.Errorf("agent has not received or coined this symbol")
		}
		e.Symbol = e.Input
	}
	a.Inventory[e.Symbol]++
	s.Agents[e.Target].Inventory[e.Symbol]++
	return nil
}
