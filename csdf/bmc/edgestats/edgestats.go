// Package edgestats counts what a model takes at each edge it steps by,
// for --stats (report.EdgeStats): the walk of csdf/bmc/explore and a model
// whose transitions are code (csdf/bmc/emitted) count alike, here.
package edgestats

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// Counter counts what a model takes at each edge, by its index; what it
// is told outside an edge it counts aside and drops.
type Counter struct {
	edges   map[int]*edgeTally
	at      *edgeTally
	outside *edgeTally
}

// edgeTally is what a model took at an edge so far (report.EdgeStats).
type edgeTally struct {
	tried, offered, conjuncts, held, successors, checked int
	ranged                                               map[string]bool
	prunedBy                                             map[string]int
}

func newEdgeTally() *edgeTally {
	return &edgeTally{ranged: map[string]bool{}}
}

// New is a Counter of nothing counted yet.
func New() *Counter {
	outside := newEdgeTally()
	return &Counter{edges: map[int]*edgeTally{}, at: outside, outside: outside}
}

// Enter begins counting what the edge of the index i takes, until Leave.
func (c *Counter) Enter(i int) {
	t, ok := c.edges[i]
	if !ok {
		t = newEdgeTally()
		c.edges[i] = t
	}
	c.at = t
}

// Leave ends counting what the edge Enter named takes: what is told
// until the next Enter is counted aside and dropped.
func (c *Counter) Leave() { c.at = c.outside }

// Tried counts n values of the fields, the full product a model ranges
// over.
func (c *Counter) Tried(n int) { c.at.tried += n }

// Offered counts a value of the fields offered to the guard, one that
// pruning left.
func (c *Counter) Offered() { c.at.offered++ }

// Conjunct counts a conjunct of the guard evaluated.
func (c *Counter) Conjunct() { c.at.conjuncts++ }

// Pruned counts got values of the fields one pruning step of the kind
// kind dropped (report.EdgeStats.PrunedBy).
func (c *Counter) Pruned(kind string, got int) {
	if got > 0 {
		if c.at.prunedBy == nil {
			c.at.prunedBy = map[string]int{}
		}
		c.at.prunedBy[kind] += got
	}
}

// Checked counts a valuation after the step checked against the post.
func (c *Counter) Checked() { c.at.checked++ }

// Ranged counts what nothing determined, which ranged over its type, as a
// message names it.
func (c *Counter) Ranged(what string) { c.at.ranged[what] = true }

// Held counts a value of the fields the whole guard held of, and the
// successors it gave.
func (c *Counter) Held(successors int) {
	c.at.held++
	c.at.successors += successors
}

// Add counts what o counted as well.
func (c *Counter) Add(o *Counter) {
	for i, t := range o.edges {
		c.Enter(i)
		c.at.add(t)
	}
	c.Leave()
}

// add tallies what o tallied as well.
func (t *edgeTally) add(o *edgeTally) {
	t.tried += o.tried
	t.offered += o.offered
	t.conjuncts += o.conjuncts
	t.held += o.held
	t.successors += o.successors
	t.checked += o.checked
	for r := range o.ranged {
		t.ranged[r] = true
	}
	for k, n := range o.prunedBy {
		if t.prunedBy == nil {
			t.prunedBy = map[string]int{}
		}
		t.prunedBy[k] += n
	}
}

// Stats is what each edge took, the most valuations checked first, then
// in the diagram's order, describe naming the edge of an index; an error
// when what each kind pruned does not add up to what was pruned.
func (c *Counter) Stats(describe func(i int) string) ([]report.EdgeStats, error) {
	out := make([]report.EdgeStats, 0, len(c.edges))
	for _, i := range slices.Sorted(maps.Keys(c.edges)) {
		t := c.edges[i]
		pruned, by := t.tried-t.offered, maps.Clone(t.prunedBy)
		if by == nil {
			by = map[string]int{}
		}
		sum := 0
		for _, n := range by {
			sum += n
		}
		if sum != pruned {
			return nil, fmt.Errorf("internal error: %s pruned %d, but its kinds of pruning step %v add up to %d", describe(i), pruned, by, sum)
		}
		out = append(out, report.EdgeStats{Edge: describe(i), Index: i, Tried: t.tried, Pruned: pruned, PrunedBy: by,
			GuardEvaluated: t.conjuncts, GuardHeld: t.held, Checked: t.checked, Successors: t.successors, Ranged: slices.Sorted(maps.Keys(t.ranged))})
	}
	slices.SortStableFunc(out, func(a, b report.EdgeStats) int { return b.Checked - a.Checked })
	return out, nil
}
