package core

import (
	"fmt"
	"slices"
)

// InputEdge is an edge on the channel of a CSDF-INPUTS line, as its
// positions are checked against it: Name names it in a refusal, and
// Received says of each field, in order, whether the edge receives it.
type InputEdge struct {
	Name     string
	Received []bool
}

// InputPositionsWellFormed refuses the CSDF-INPUTS line at line of
// channel, giving the fields at positions, that docs/NEXT_STATE_FUNCTIONS.md
// refuses: one listing a position twice, one on a channel no edge of
// subject carries, edges being the edges of subject on channel, and one at
// a position that is not a received field of every one of them.
func InputPositionsWellFormed(subject, channel string, line int, positions []int, edges []InputEdge) error {
	for i, p := range positions {
		if slices.Contains(positions[:i], p) {
			return fmt.Errorf("the CSDF-INPUTS of %s at line %d lists the position %d twice", channel, line, p)
		}
	}
	if len(edges) == 0 {
		return fmt.Errorf("the CSDF-INPUTS of %s at line %d: no edge of %s is on %s", channel, line, subject, channel)
	}
	for _, e := range edges {
		for _, p := range positions {
			if p > len(e.Received) || !e.Received[p-1] {
				return fmt.Errorf("the CSDF-INPUTS of %s at line %d: the edge %s has no received field at position %d", channel, line, e.Name, p)
			}
		}
	}
	return nil
}
