package core

import (
	"fmt"
	"slices"
)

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
