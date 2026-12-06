package core

import "fmt"

// OutEdge is an edge out of the state Src, named as the reader of the
// diagram names it.
type OutEdge struct {
	Src  string
	Name string
}

// EndAlone refuses the end edge named end, from the state src, when one of
// edges leaves src: an end edge leaves only a state with no other edge out
// (docs/CLAUSE_DESIGN.md, termination), since a state that can terminate
// may refuse every other event.
func EndAlone(end, src string, edges []OutEdge) error {
	for _, o := range edges {
		if o.Src == src {
			return fmt.Errorf("%s leaves a state with another edge out, %s: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)", end, o.Name)
		}
	}
	return nil
}
