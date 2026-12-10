package core

import (
	"fmt"
	"maps"
	"slices"
)

// SourceOf is the state an edge of type E leaves: Edge.Source, or that of
// an edge of a reader of diagrams as written.
type SourceOf[E any] func(E) string

// Source is the state e leaves.
func (e Edge) Source() string { return e.Src }

// Name is e as a diagram writes it with no clause (EdgeName).
func (e Edge) Name() string { return EdgeName(e.Src, e.Dst, e.Event.Label()) }

// Described is e as a message of a tool names it: its Name and where it
// was drawn (DrawnNote).
func (e Edge) Described() string { return e.Name() + DrawnNote(e.Drawn) }

// EdgeName is the edge from src to dst on the event label as a diagram
// writes it with no clause: the name EndBesideError gives an edge.
func EdgeName(src, dst, label string) string {
	return fmt.Sprintf("%s --> %s : %s", src, dst, label)
}

// Name is e as the errors refusing it name it (EndName).
func (e End) Name() string { return EndName(e.Src) }

// EndName is the end edge from src as the errors refusing it name it:
// EndBesideError and EndGuardError.
func EndName(src string) string { return "the end edge from " + src }

// Sources are the sources of edges, each told by source, in their order:
// the srcs EdgeOutOf reads.
func Sources[E any](edges []E, source SourceOf[E]) []string {
	srcs := make([]string, len(edges))
	for i, e := range edges {
		srcs[i] = source(e)
	}
	return srcs
}

// EdgeOutOf is the index in srcs, the sources of the edges of a diagram,
// of the first edge out of the state src, and whether there is one: an
// end edge from src leaves a state with another edge out when there is,
// which docs/CLAUSE_DESIGN.md (termination) refuses.
func EdgeOutOf(src string, srcs []string) (int, bool) {
	i := slices.Index(srcs, src)
	return i, i >= 0
}

// EndBesideError refuses the end edge End, from a state the edge Edge
// also leaves, each named as the reader of the diagram names it: a state
// that can terminate may refuse every other event (EdgeOutOf).
type EndBesideError struct {
	End  string
	Edge string
}

func (e *EndBesideError) Error() string {
	return fmt.Sprintf("%s leaves a state with another edge out, %s: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)", e.End, e.Edge)
}

// EndGuardError refuses the end edge End, from the state State, for its
// guard: State has no edge out (EndBesideError), so its values cannot
// change there, and a guard on its end edge could only choose between
// terminating and deadlocking, which the guards of the edges into State
// say already. csdf.Plain refuses with it; the diagram JSON has no field
// for a guard on an end edge, and its reader refuses one as unknown.
type EndGuardError struct {
	End   string
	State string
}

func (e *EndGuardError) Error() string {
	return fmt.Sprintf("%s has a guard, which an end edge does not have: guard the edges into %s instead (docs/CLAUSE_DESIGN.md)", e.End, e.State)
}

// EndsAlone is d with each end edge from a state with another edge out
// written as a tau edge, after the last edge out of its state, into the
// state done, whose end edge it is (docs/CLAUSE_DESIGN.md, termination).
// When d holds done, done is a state with an end edge and no edge out, and
// is refused otherwise; when d does not, done is written, labelled label,
// with an end edge of its own. A tau edge alike one d holds is merged with
// it (Dedup). d itself when no end edge is beside other edges.
func EndsAlone(d *Diagram, done, label string) (*Diagram, error) {
	srcs := Sources(d.Edges, Edge.Source)
	var ends, beside []End
	for _, e := range d.Ends {
		if _, ok := EdgeOutOf(e.Src, srcs); ok {
			beside = append(beside, e)
		} else {
			ends = append(ends, e)
		}
	}
	if len(beside) == 0 {
		return d, nil
	}
	last := map[string]int{}
	for i, src := range srcs {
		last[src] = i
	}
	out := *d
	out.Edges = nil
	for i, e := range d.Edges {
		out.Edges = append(out.Edges, e)
		if last[e.Src] != i {
			continue
		}
		for _, end := range beside {
			if end.Src == e.Src {
				out.Edges = append(out.Edges, Edge{Src: end.Src, Dst: done, Event: Event{Channel: Tau}, Drawn: Merged(end.Drawn)})
			}
		}
	}
	out.Edges = Dedup(out.Edges)
	var drawn [][]Position
	for _, end := range beside {
		drawn = append(drawn, end.Drawn)
	}
	out.Ends = slices.Clone(ends)
	if slices.Contains(d.States, done) {
		if _, ok := EdgeOutOf(done, srcs); ok || !slices.ContainsFunc(ends, func(e End) bool { return e.Src == done }) {
			return nil, fmt.Errorf("core.EndsAlone: the state %s is not one that only terminates", done)
		}
		i := slices.IndexFunc(out.Ends, func(e End) bool { return e.Src == done })
		out.Ends[i].Drawn = Merged(append([][]Position{out.Ends[i].Drawn}, drawn...)...)
		return &out, nil
	}
	out.States = append(slices.Clone(d.States), done)
	out.Labels = maps.Clone(d.Labels)
	if out.Labels == nil {
		out.Labels = map[string]string{}
	}
	out.Labels[done] = label
	out.Ends = append(out.Ends, End{Src: done, Drawn: Merged(drawn...)})
	return &out, nil
}
