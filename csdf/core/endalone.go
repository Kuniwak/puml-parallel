package core

import (
	"fmt"
	"maps"
	"slices"
)

// Sources are the sources of edges, in their order: the srcs EdgeOutOf
// reads.
func Sources(edges []Edge) []string {
	srcs := make([]string, len(edges))
	for i, e := range edges {
		srcs[i] = e.Src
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

// EndsAlone is d with each end edge from a state with another edge out
// written as a tau edge, the end edge's guard on it, after the last edge
// out of its state, into the state done, whose end edge it is (docs/CLAUSE_DESIGN.md, termination). When d holds
// done, done is a state with an end edge and no edge out, and is refused
// otherwise; when d does not, done is written, labelled label, with an end
// edge of its own. d itself when no end edge is beside other edges.
func EndsAlone(d *Diagram, done, label string) (*Diagram, error) {
	srcs := Sources(d.Edges)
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
				out.Edges = append(out.Edges, Edge{Src: end.Src, Dst: done, Event: Event{Channel: Tau}, Guard: end.Guard})
			}
		}
	}
	out.Ends = ends
	if slices.Contains(d.States, done) {
		if _, ok := EdgeOutOf(done, srcs); ok || !slices.ContainsFunc(ends, func(e End) bool { return e.Src == done }) {
			return nil, fmt.Errorf("core.EndsAlone: the state %s is not one that only terminates", done)
		}
		return &out, nil
	}
	out.States = append(slices.Clone(d.States), done)
	out.Labels = maps.Clone(d.Labels)
	if out.Labels == nil {
		out.Labels = map[string]string{}
	}
	out.Labels[done] = label
	out.Ends = append(out.Ends, End{Src: done})
	return &out, nil
}
