package engine

import (
	"bicameral-protocol/wire"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
)

const N = 12
const Steps = 240

type Agent struct {
	Prior float64 `json:",string"`
	// Weighted edges from each observed context to symbols, private to this agent.
	Lex [2]map[int]int
}
type Symbol struct {
	Founder, Birth int
	Mu             float64 `json:",string"`
}
type Event struct {
	Before, After                                    float64 `json:",string"`
	Model                                            bool
	T, Speaker, Listener, Seen, HeardContext, Symbol int
	Invented                                         bool
	Influence, Voice                                 float64 `json:",string"`
	Parents                                          [2]string
	Hash                                             string
}
type Graph struct {
	Trust        [N][N]float64
	Seed         int64
	Alpha, Gamma float64 `json:",string"`
	Bridge       bool
	Neighbors    [N][]int
	Agents       [N]Agent
	Symbols      map[int]Symbol
	Events       []Event
}

func digest(e Event) string {
	e.Hash = ""
	b, _ := json.Marshal(e)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func (g *Graph) influence(i int) float64 {
	a := g.Agents[i]
	sum, count := 0., 0
	// Stable logical birth order avoids randomized map iteration.
	for _, e := range g.Events {
		if !e.Invented {
			continue
		}
		s := e.Symbol
		w := a.Lex[0][s] + a.Lex[1][s]
		sum += float64(w) * g.Symbols[s].Mu
		count += w
	}
	if count == 0 {
		return a.Prior
	}
	return (1-g.Alpha)*a.Prior + g.Alpha*sum/float64(count)
}
func (g *Graph) voice(i, t int) [Steps + 1]float64 {
	var visible [N]bool
	for _, j := range g.Neighbors[i] {
		visible[j] = true
	}
	var local, global, out [Steps + 1]float64
	l, b := 0., 0.
	for _, e := range g.Events {
		w := math.Exp(-float64(t-e.T) / 24)
		if visible[e.Speaker] {
			weighted := w * g.Trust[i][e.Speaker]
			local[e.Symbol] += weighted
			l += weighted
		}
		if g.Gamma > 0 {
			global[e.Symbol] += w
			b += w
		}
	}
	for s := range out {
		if l > 0 {
			out[s] += (1 - g.Gamma) * local[s] / l
		}
		if b > 0 {
			out[s] += g.Gamma * global[s] / b
		}
	}
	return out
}
func observe(i, t int, noise float64) int {
	m := 0
	if i < N/2 && t > Steps/2 {
		m = 1
	}
	if noise < 0.08 {
		return 1 - m
	}
	return m
}
func Run(cfg wire.Config, choose func(wire.Choice) int, emit func(Event)) *Graph {
	seed, alpha, gamma, bridge := cfg.Seed, cfg.Alpha, cfg.Gamma, cfg.Bridge
	calls := 0
	r := rand.New(rand.NewSource(seed))
	g := &Graph{Seed: seed, Alpha: alpha, Gamma: gamma, Bridge: bridge, Symbols: map[int]Symbol{}}
	var last [N]string
	for i := range g.Agents {
		g.Agents[i] = Agent{0.1 + 0.8*r.Float64(), [2]map[int]int{{}, {}}}
		for j := range g.Agents {
			if i != j && (i/6 == j/6 || bridge && (i == 5 && j == 6 || i == 6 && j == 5)) {
				g.Trust[i][j] = 1
				g.Neighbors[i] = append(g.Neighbors[i], j)
			}
		}
	}
	for t := 1; t <= cfg.Steps; t++ {
		i := r.Intn(N)
		adj := g.Neighbors[i]
		j := adj[r.Intn(len(adj))]
		m, h := observe(i, t, r.Float64()), observe(j, t, r.Float64())
		u := r.Float64() // Always draw, even when inventing, to pair ablations.
		lex := g.Agents[i].Lex[m]
		c, v := g.influence(i), g.voice(i, t)
		model := false
		s := t
		born := len(lex) == 0
		if born {
			g.Symbols[s] = Symbol{i, t, c}
		} else {
			total := 0
			for _, w := range lex {
				total += w
			}
			var mass [Steps + 1]float64
			z := 0.
			for k := 1; k < t; k++ {
				if lex[k] == 0 && v[k] == 0 {
					continue
				}
				energy := c*v[k] + (1-c)*float64(lex[k])/float64(total)
				mass[k] = math.Exp(energy / 0.08)
				z += mass[k]
			}
			x := u * z
			for k, p := range mass {
				if p == 0 {
					continue
				}
				s = k
				x -= p
				if x < 0 {
					break
				}
			}
			if calls < cfg.Calls {
				ids := []int{}
				for k, p := range mass {
					if p > 0 {
						ids = append(ids, k)
					}
				}
				if len(ids) >= 2 {
					sort.SliceStable(ids, func(a, b int) bool { return mass[ids[a]] > mass[ids[b]] })
					a, b := ids[0], ids[1]
					if calls%2 == 1 {
						a, b = b, a
					}
					s = choose(wire.Choice{T: t, Agent: i, Context: m, A: a, B: b, ScoreA: mass[a] / z, ScoreB: mass[b] / z})
					if s != a && s != b {
						panic("invalid choice")
					}
					model = true
					calls++
				}
			}
		}
		// Update only the listener's directed edge, from its own prior associations.
		before := g.Trust[j][i]
		agree, other := g.Agents[j].Lex[h][s], g.Agents[j].Lex[1-h][s]
		target := 1 + 0.9*float64(agree-other)/float64(agree+other+2)
		after := before + cfg.Rate*(target-before)
		g.Trust[j][i] = after
		lex[s]++
		g.Agents[j].Lex[h][s]++
		e := Event{before, after, model, t, i, j, m, h, s, born, c, v[s], [2]string{last[i], last[j]}, ""}
		e.Hash = digest(e)
		last[i], last[j] = e.Hash, e.Hash
		g.Events = append(g.Events, e)
		if emit != nil {
			emit(e)
		}
	}
	return g
}
