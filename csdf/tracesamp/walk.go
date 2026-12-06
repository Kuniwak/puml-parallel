// Package tracesamp samples the traces of a Composable State Diagram with
// every guard taken as true, tau steps silent. A trace's node is the set of
// states the diagram may be in after it (subset construction), so traces
// are distinct sequences however nondeterministic the diagram is.
package tracesamp

import (
	"math/rand/v2"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// Sampler walks the traces of one diagram.
type Sampler struct {
	d *core.Diagram
	g tracechk.Graph
	m tracechk.Match
	// shapes are the visible events of the diagram as core.AllEvents gives
	// them.
	shapes []core.Event
}

// New is the Sampler of d, its structure read as tracechk reads it: every
// guard true, tau steps silent, a trace event performed by the edges m
// matches it with.
func New(d *core.Diagram, m tracechk.Match) *Sampler {
	return &Sampler{d: d, g: tracechk.GraphOf(d), m: m, shapes: core.AllEvents([]*core.Diagram{d})}
}

// Node is a trace and the states the diagram may be in after it.
type Node struct {
	Trace  []string
	States map[string]bool
}

func (s *Sampler) root() Node {
	return Node{Trace: []string{}, States: s.g.TauClosure(map[string]bool{s.d.Init: true})}
}

// Events are the visible events some state of n can perform, one of each
// shape (core.Event.SameShape) spelled as core.Diagram.EventOfShape names it,
// sorted.
func (s *Sampler) Events(n Node) []string {
	var events []string
	for _, e := range s.g.EnabledShapes(n.States) {
		events = append(events, s.d.EventOfShape(e).Label())
	}
	slices.Sort(events)
	return events
}

// After is the node of n's trace followed by event.
func (s *Sampler) After(n Node, event string) Node {
	return Node{Trace: append(slices.Clone(n.Trace), event), States: s.g.After(s.m, n.States, event)}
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
