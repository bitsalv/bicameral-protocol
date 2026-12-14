package engine

import (
	"bicameral-protocol/wire"
	"reflect"

	"testing"
)

func TestPairedReplay(t *testing.T) {
	a, b := simulate(42, 0, 0, true), simulate(42, 1, 0, true)
	if !reflect.DeepEqual(b, simulate(42, 1, 0, true)) {
		t.Fatal("replay")
	}
	changed := false
	var last [N]string
	for k, e := range b.Events {
		f := a.Events[k]
		if f.Speaker != e.Speaker || f.Listener != e.Listener || f.Seen != e.Seen || f.HeardContext != e.HeardContext || f.Invented != e.Invented {
			t.Fatal("unpaired", k)
		}
		if f.Influence != a.Agents[f.Speaker].Prior {
			t.Fatal("prior")
		}
		if f.Symbol != e.Symbol {
			changed = true
		}
		if e.Parents != [2]string{last[e.Speaker], last[e.Listener]} || digest(e) != e.Hash {
			t.Fatal("history")
		}
		last[e.Speaker], last[e.Listener] = e.Hash, e.Hash
	}
	if !changed {
		t.Fatal("no effect")
	}
}
func TestPartition(t *testing.T) {
	for s := int64(0); s < 20; s++ {
		g := simulate(s, 1, 0, false)
		for _, e := range g.Events {
			if e.Speaker/6 != e.Listener/6 || e.Speaker/6 != g.Symbols[e.Symbol].Founder/6 {
				t.Fatal("leak", e)
			}
		}
	}
}
func TestGlobal(t *testing.T) {
	g := simulate(42, 1, 1, false)
	if g.voice(0, Steps+1) != g.voice(11, Steps+1) {
		t.Fatal("global voice differs")
	}
}

func simulate(seed int64, a, g float64, b bool) *Graph {
	return Run(wire.Config{Seed: seed, Alpha: a, Gamma: g, Bridge: b, Steps: Steps, Rate: 0.4}, nil, nil)
}
func TestAdaptive(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		a := simulate(seed, 1, 0, true)
		b := Run(wire.Config{Seed: seed, Alpha: 1, Steps: Steps, Bridge: true}, nil, nil)
		var w [N][N]float64
		for i, list := range a.Neighbors {
			for _, j := range list {
				w[i][j] = 1
			}
		}
		for k, e := range a.Events {
			f := b.Events[k]
			if e.Before != w[e.Listener][e.Speaker] || e.After < 0.1 || e.After > 1.9 || f.After != 1 || f.Speaker != e.Speaker || f.Listener != e.Listener {
				t.Fatal(e)
			}
			w[e.Listener][e.Speaker] = e.After
		}
		if w != a.Trust || w == b.Trust {
			t.Fatal("weights")
		}
	}
}
