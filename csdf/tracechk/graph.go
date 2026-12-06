package tracechk

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// Graph is the edges of a diagram by source, in the order the diagram lists
// them: its structure, read with every guard taken as true.
//
// An end edge from q is a tau edge, its guard kept, from q to the terminated
// state, TerminatedState unless the diagram has a state of that ID, as
// composition reads it (core.Compose). The terminated state's only edge is ✓
// (lts.Tick) to a state with no edge out, after which nothing happens. So a
// state with an end edge is unstable, the terminated state is stable and
// refuses every visible event, and every other stable state refuses ✓.
type Graph map[string][]core.Edge

// TerminatedState is the ID of the terminated state of a Graph, the state an
// end edge leads to, when the diagram has no state of that ID; it is spelled
// as an end edge's target is.
const TerminatedState = "[*]"

// TickedState is the ID of the state of a Graph after ✓, when the diagram has
// no state of that ID.
const TickedState = "[✓]"

// GraphOf is the graph of d.
func GraphOf(d *core.Diagram) Graph {
	g := Graph{}
	for _, e := range Terminating(d).Edges {
		g[e.Src] = append(g[e.Src], e)
	}
	return g
}

// Terminating is d with its end edges read as Graph reads them: each a tau
// edge, its guard kept, to the terminated state, whose only edge is ✓ to
// the state after it, both states added and holding no variable. d itself
// when it has no end edge, so that Terminating(Terminating(d)) is
// Terminating(d).
func Terminating(d *core.Diagram) *core.Diagram {
	if len(d.Ends) == 0 {
		return d
	}
	taken := map[string]bool{}
	for _, s := range d.States {
		taken[s] = true
	}
	done := clause.Fresh(taken, TerminatedState)
	taken[done] = true
	ticked := clause.Fresh(taken, TickedState)
	out := *d
	out.States = append(slices.Clone(d.States), done, ticked)
	out.Edges = slices.Clone(d.Edges)
	for _, e := range d.Ends {
		out.Edges = append(out.Edges, core.Edge{Src: e.Src, Dst: done, Event: core.Event{Channel: core.Tau}, Guard: e.Guard})
	}
	out.Edges = append(out.Edges, core.Edge{Src: done, Dst: ticked, Event: core.Event{Channel: lts.Tick}})
	out.Ends = nil
	return &out
}

func (g Graph) taus(s string) []core.Edge {
	var ts []core.Edge
	for _, e := range g[s] {
		if e.Event.Channel == core.Tau {
			ts = append(ts, e)
		}
	}
	return ts
}

func (g Graph) next(s, event string) []core.Edge {
	var ns []core.Edge
	for _, e := range g[s] {
		if e.Event.Channel != core.Tau && Matches(e.Event, event) {
			ns = append(ns, e)
		}
	}
	return ns
}

// TauClosure is states with every state a run of tau edges reaches from one
// of them.
func (g Graph) TauClosure(states map[string]bool) map[string]bool {
	out := map[string]bool{}
	var todo []string
	for s := range states {
		out[s] = true
		todo = append(todo, s)
	}
	for len(todo) > 0 {
		s := todo[0]
		todo = todo[1:]
		for _, e := range g.taus(s) {
			if !out[e.Dst] {
				out[e.Dst] = true
				todo = append(todo, e.Dst)
			}
		}
	}
	return out
}

// After are the states the diagram may be in after performing event,
// from one of states, tau edges after it followed: tau-closed, and empty
// when no state of states has an edge for event.
func (g Graph) After(states map[string]bool, event string) map[string]bool {
	next := map[string]bool{}
	for s := range states {
		for _, e := range g.next(s, event) {
			next[e.Dst] = true
		}
	}
	return g.TauClosure(next)
}

// Stable says whether s has no tau edge.
func (g Graph) Stable(s string) bool { return len(g.taus(s)) == 0 }

// Refuses says whether s is stable and has no edge for any of events: it
// has no blocker.
func (g Graph) Refuses(s string, events []string) bool {
	return len(g.Blockers(s, events)) == 0
}

// Blockers are the edges out of s that keep it from refusing events, in
// order: its tau edges and its edges for any of them. s refuses events iff
// every one of them is disabled.
func (g Graph) Blockers(s string, events []string) []core.Edge {
	var bs []core.Edge
	for _, e := range g[s] {
		if e.Event.Channel == core.Tau || slices.ContainsFunc(events, func(x string) bool { return Matches(e.Event, x) }) {
			bs = append(bs, e)
		}
	}
	return bs
}

// EnabledShapes are the visible events of the edges out of states, one of
// each shape (core.Event.SameShape), the first met in the order of the
// sorted states and of their edges.
func (g Graph) EnabledShapes(states map[string]bool) []core.Event {
	var shapes []core.Event
	for _, s := range sorted(states) {
		for _, e := range g[s] {
			if e.Event.Channel == core.Tau || slices.ContainsFunc(shapes, e.Event.SameShape) {
				continue
			}
			shapes = append(shapes, e.Event)
		}
	}
	return shapes
}
