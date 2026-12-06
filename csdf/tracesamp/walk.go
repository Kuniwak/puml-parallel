// Package tracesamp samples the traces of a Composable State Diagram with
// every guard taken as true, tau steps silent. A trace's node is the set of
// states the diagram may be in after it (subset construction), so traces
// are distinct sequences however nondeterministic the diagram is.
package tracesamp

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// Sampler walks the traces of one diagram.
type Sampler struct {
	l *lts.LTS
	// events are the events of the visible labels of l.
	events map[string]core.Event
	// shapes are the visible events of the diagram as core.AllEvents gives
	// them.
	shapes []core.Event
}

// New is the Sampler of d: its LTS with every guard true, an edge's label
// its event as core.Event.Label writes it.
func New(d *core.Diagram) *Sampler {
	ids := map[string]lts.State{}
	id := func(s string) lts.State {
		if i, ok := ids[s]; ok {
			return i
		}
		ids[s] = len(ids)
		return ids[s]
	}
	l := lts.New(id(d.Init))
	events := map[string]core.Event{}
	for _, e := range d.Edges {
		label := e.Event.Label()
		if e.Event.Channel == core.Tau {
			label = lts.Tau
		} else {
			events[label] = e.Event
		}
		l.Add(id(e.Src), label, id(e.Dst))
	}
	return &Sampler{l: l, events: events, shapes: core.AllEvents([]*core.Diagram{d})}
}

// Node is a trace and the states the diagram may be in after it.
type Node struct {
	Trace  []string
	States lts.Set
}

func (s *Sampler) root() Node {
	return Node{Trace: []string{}, States: s.l.TauClosure(lts.Set{s.l.Init: true})}
}

// Events are the visible events some state of n can perform, sorted.
func (s *Sampler) Events(n Node) []string {
	return slices.Sorted(maps.Keys(s.l.Initials(n.States)))
}

// After is the node of n's trace followed by event.
func (s *Sampler) After(n Node, event string) Node {
	return Node{Trace: append(slices.Clone(n.Trace), event), States: s.l.After(n.States, event)}
}

// Verdict is what a walk does after visiting a node.
type Verdict int

const (
	// Go goes on.
	Go Verdict = iota
	// Skip goes on but leaves out the traces the node's trace begins.
	Skip
	// Stop ends the walk.
	Stop
)

// Visit is told each node a walk visits and says what the walk does next.
type Visit func(Node) Verdict

// Walk visits nodes one after another until visit says Stop or none is left.
type Walk func(visit Visit)

// BFS is the walk visiting every trace of at most depth events breadth
// first, the events after a trace in sorted order.
func (s *Sampler) BFS(depth int) Walk {
	return func(visit Visit) {
		queue := []Node{s.root()}
		for len(queue) > 0 {
			n := queue[0]
			queue = queue[1:]
			v := visit(n)
			if v == Stop {
				return
			}
			if v == Skip || len(n.Trace) == depth {
				continue
			}
			for _, e := range s.Events(n) {
				queue = append(queue, s.After(n, e))
			}
		}
	}
}

// DFS is the walk visiting every trace of at most depth events depth first,
// a trace before the traces it begins, the events after a trace in sorted
// order.
func (s *Sampler) DFS(depth int) Walk {
	return func(visit Visit) {
		var dfs func(n Node) bool
		dfs = func(n Node) bool {
			v := visit(n)
			if v == Stop {
				return false
			}
			if v == Skip || len(n.Trace) == depth {
				return true
			}
			for _, e := range s.Events(n) {
				if !dfs(s.After(n, e)) {
					return false
				}
			}
			return true
		}
		dfs(s.root())
	}
}

// RandomWalk is the node a random walk from the start ends in: each step
// takes one of the events the current state set can perform, drawn from rng
// as likely as its weight, until depth steps or no event of a positive
// weight is enabled.
func (s *Sampler) RandomWalk(depth int, rng *rand.Rand, weight func(event string) float64) Node {
	n := s.root()
	for len(n.Trace) < depth {
		events := s.Events(n)
		weights := make([]float64, len(events))
		total := 0.0
		for i, e := range events {
			weights[i] = weight(e)
			total += weights[i]
		}
		if total <= 0 {
			break
		}
		n = s.After(n, events[draw(rng, weights, total)])
	}
	return n
}

// RandomWalks is the walk visiting the nodes count random walks end in, as
// RandomWalk takes each.
func (s *Sampler) RandomWalks(depth, count int, rng *rand.Rand, weight func(event string) float64) Walk {
	return func(visit Visit) {
		for range count {
			if visit(s.RandomWalk(depth, rng, weight)) == Stop {
				return
			}
		}
	}
}

// draw is an index of weights drawn from rng as likely as its weight; total,
// their sum, is positive. Rounding past the end falls to the last positive
// weight.
func draw(rng *rand.Rand, weights []float64, total float64) int {
	r := rng.Float64() * total
	chosen := -1
	for i, w := range weights {
		if w <= 0 {
			continue
		}
		chosen = i
		if r < w {
			break
		}
		r -= w
	}
	return chosen
}
