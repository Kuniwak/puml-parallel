package explore

import (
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
	// counts says whether it counts what is pruned, which the walk then
	// tells pruned, the values of the fields, of those tried, that one
	// pruning step dropped, by its kind (EdgeStats.PrunedBy).
	counts() bool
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
	// stats is what each edge took, nil when nothing was counted.
	stats(m *Model) []EdgeStats
}

// noObserver is told everything and counts nothing.
type noObserver struct{}

func (noObserver) enter(int)                {}
func (noObserver) leave()                   {}
func (noObserver) tried(int)                {}
func (noObserver) offered()                 {}
func (noObserver) conjunct()                {}
func (noObserver) counts() bool             { return false }
func (noObserver) pruned(string, int)       {}
func (noObserver) held(int)                 {}
func (noObserver) checked()                 {}
func (noObserver) ranged(string)            {}
func (noObserver) stats(*Model) []EdgeStats { return nil }

// counter counts what the walk takes at each edge, by its index; what it
// is told outside an edge it counts aside and drops.
type counter struct {
	edges   map[int]*edgeTally
	at      *edgeTally
	outside *edgeTally
}

// edgeTally is what the walk took at an edge so far (EdgeStats).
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

// stats is what each edge took, the most valuations checked first, then
// in the diagram's order.
func (c *counter) stats(m *Model) []EdgeStats {
	out := make([]EdgeStats, 0, len(c.edges))
	for _, i := range slices.Sorted(maps.Keys(c.edges)) {
		t := c.edges[i]
		out = append(out, EdgeStats{Edge: m.edges[i].describe(), Tried: t.tried, Pruned: t.tried - t.offered, PrunedBy: prunedBy(t.tried-t.offered, t.prunedBy),
			GuardEvaluated: t.conjuncts, GuardHeld: t.held, Checked: t.checked, Successors: t.successors, Ranged: slices.Sorted(maps.Keys(t.ranged))})
	}
	slices.SortStableFunc(out, func(a, b EdgeStats) int { return b.Checked - a.Checked })
	return out
}

// prunedBy is what each kind of pruning step dropped of the pruned values,
// those no step dropped under PrunedDrawn.
func prunedBy(pruned int, by map[string]int) map[string]int {
	out := maps.Clone(by)
	if out == nil {
		out = map[string]int{}
	}
	for _, n := range by {
		pruned -= n
	}
	if pruned > 0 {
		out[PrunedDrawn] = pruned
	}
	return out
}
