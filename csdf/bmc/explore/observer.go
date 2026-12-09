package explore

import (
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"maps"
	"slices"
)

// observer is told what a walk takes at the edges it steps by
// (csdfbmc/explore.py, EdgeStats): between enter and leave, what it takes
// at that edge; anything else it is told outside them is no edge's.
type observer interface {
	// enter begins the steps of the edge of the index i from a state, and
	// leave ends them.
	enter(i int)
	leave()
	// tried is told the values of the fields in the full product the walk
	// ranges over, offered each value of them the guard's steps leave.
	tried(n int)
	offered()
	// conjunct is told each conjunct of the guard evaluated.
	conjunct()
	// counts says whether the observer counts what pruning drops, so that
	// a caller works out how much only for one that does.
	counts() bool
	// pruned is told the number n of the values of the fields, of those
	// tried, that one pruning step dropped, by its kind
	// (report.EdgeStats.PrunedBy).
	pruned(kind string, n int)
	// held is told a value the whole guard held of and the successors it
	// gave.
	held(successors int)
	// checked is told each valuation after the step checked against the
	// post.
	checked()
	// ranged is told what nothing determined, which ranged over its type,
	// as a message names it.
	ranged(what string)
	// stats is what each edge took, nil when nothing was counted; an error
	// when what each kind pruned does not add up to what was pruned.
	stats(m *Model) ([]report.EdgeStats, error)
}

// noObserver is told everything and counts nothing.
type noObserver struct{}

func (noObserver) enter(int)                                {}
func (noObserver) leave()                                   {}
func (noObserver) tried(int)                                {}
func (noObserver) offered()                                 {}
func (noObserver) conjunct()                                {}
func (noObserver) counts() bool                             { return false }
func (noObserver) pruned(string, int)                       {}
func (noObserver) held(int)                                 {}
func (noObserver) checked()                                 {}
func (noObserver) ranged(string)                            {}
func (noObserver) stats(*Model) ([]report.EdgeStats, error) { return nil, nil }

// counter counts what the walk takes at each edge, by its index; what it
// is told outside an edge it counts aside and drops.
type counter struct {
	edges   map[int]*edgeTally
	at      *edgeTally
	outside *edgeTally
}

// edgeTally is what the walk took at an edge so far (report.EdgeStats).
type edgeTally struct {
	tried, offered, conjuncts, held, successors, checked int
	ranged                                               map[string]bool
	prunedBy                                             map[string]int
}

func newEdgeTally() *edgeTally {
	return &edgeTally{ranged: map[string]bool{}}
}

func newCounter() *counter {
	outside := newEdgeTally()
	return &counter{edges: map[int]*edgeTally{}, at: outside, outside: outside}
}

func (c *counter) enter(i int) {
	t, ok := c.edges[i]
	if !ok {
		t = newEdgeTally()
		c.edges[i] = t
	}
	c.at = t
}

func (c *counter) leave()       { c.at = c.outside }
func (c *counter) tried(n int)  { c.at.tried += n }
func (c *counter) offered()     { c.at.offered++ }
func (c *counter) conjunct()    { c.at.conjuncts++ }
func (c *counter) counts() bool { return true }
func (c *counter) pruned(kind string, got int) {
	if got > 0 {
		if c.at.prunedBy == nil {
			c.at.prunedBy = map[string]int{}
		}
		c.at.prunedBy[kind] += got
	}
}
func (c *counter) checked()           { c.at.checked++ }
func (c *counter) ranged(what string) { c.at.ranged[what] = true }
func (c *counter) held(successors int) {
	c.at.held++
	c.at.successors += successors
}

// add counts what o counted as well.
func (c *counter) add(o *counter) {
	for i, t := range o.edges {
		c.enter(i)
		c.at.add(t)
	}
	c.leave()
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

// stats is what each edge took, the most valuations checked first, then
// in the diagram's order.
func (c *counter) stats(m *Model) ([]report.EdgeStats, error) {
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
			return nil, fmt.Errorf("internal error: %s pruned %d, but its kinds of pruning step %v add up to %d", m.edges[i].describe(), pruned, by, sum)
		}
		out = append(out, report.EdgeStats{Edge: m.edges[i].describe(), Index: i, Tried: t.tried, Pruned: pruned, PrunedBy: by,
			GuardEvaluated: t.conjuncts, GuardHeld: t.held, Checked: t.checked, Successors: t.successors, Ranged: slices.Sorted(maps.Keys(t.ranged))})
	}
	slices.SortStableFunc(out, func(a, b report.EdgeStats) int { return b.Checked - a.Checked })
	return out, nil
}
