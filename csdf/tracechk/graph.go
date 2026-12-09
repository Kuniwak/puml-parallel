package tracechk

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligation"
)

// Graph is the edges of a diagram by source, in the order the diagram lists
// them: its structure, read with every guard taken as true.
//
// An end edge from q is an edge from q on ✓ (lts.Tick), after the edges the
// diagram lists, into core.Omega, in which nothing happens. q has no other edge
// out, so it refuses every visible event, and every other stable state
// refuses ✓.
type Graph map[string][]core.Edge

// Alphabet are the events a state of d may perform or refuse: its visible
// events, an event per shape, named and sorted as core.Diagram.Events names
// and sorts them, then ✓ (lts.Tick), the event of an end edge.
func Alphabet(d *core.Diagram) []core.Event {
	return append(d.Events(), core.Event{Channel: lts.Tick})
}

// Terminates says whether e is the ✓ edge of an end edge in a Graph, into
// core.Omega: a report writes it as drawn, Src --> [*], names no state after
// it, and it has no clause.
func Terminates(e core.Edge) bool { return e.Dst == core.Omega }

// RefusePseudo refuses core.Pseudo, [*], the target of an end edge, as an
// event: the event of termination is ✓ (lts.Tick).
func RefusePseudo(event string) error {
	if event == core.Pseudo {
		return fmt.Errorf("%q is no event: termination is %q", core.Pseudo, lts.Tick)
	}
	return nil
}

// Ended reports whether events ends in ✓ (lts.Tick), after which nothing
// happens in a trace.
func Ended(events []string) bool {
	return len(events) > 0 && events[len(events)-1] == lts.Tick
}

// EndOf is the index in d.Ends of the end edge whose ✓ edge in GraphOf(d)
// is e, the end edge with e's source and drawn where e was; false when e is no ✓ edge of
// d (Terminates).
func EndOf(d *core.Diagram, e core.Edge) (int, bool) {
	if !Terminates(e) {
		return -1, false
	}
	i := slices.IndexFunc(d.Ends, func(end core.End) bool { return end.Src == e.Src && slices.Equal(end.Drawn, e.Drawn) })
	return i, i >= 0
}

// Enabled is when the edge e of GraphOf(d) is enabled: always, for the ✓
// edge of an end edge, which has no guard (Terminates), and otherwise as
// obligation.Enabled says.
func Enabled(d *core.Diagram, e core.Edge) (logic.Formula, error) {
	if Terminates(e) {
		return logic.True, nil
	}
	return obligation.Enabled(*d, e)
}

// GraphOf is the graph of d.
func GraphOf(d *core.Diagram) Graph {
	g := Graph{}
	for _, e := range d.Edges {
		g[e.Src] = append(g[e.Src], e)
	}
	for _, e := range d.Ends {
		g[e.Src] = append(g[e.Src], core.Edge{Src: e.Src, Dst: core.Omega, Event: core.Event{Channel: lts.Tick}, Drawn: e.Drawn})
	}
	return g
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
