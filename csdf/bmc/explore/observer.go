package explore

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/edgestats"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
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

// counter is the observer counting what the walk takes (edgestats.Counter).
type counter struct{ *edgestats.Counter }

func newCounter() *counter { return &counter{edgestats.New()} }

func (c *counter) enter(i int)                 { c.Enter(i) }
func (c *counter) leave()                      { c.Leave() }
func (c *counter) tried(n int)                 { c.Tried(n) }
func (c *counter) offered()                    { c.Offered() }
func (c *counter) conjunct()                   { c.Conjunct() }
func (c *counter) counts() bool                { return true }
func (c *counter) pruned(kind string, got int) { c.Pruned(kind, got) }
func (c *counter) checked()                    { c.Checked() }
func (c *counter) ranged(what string)          { c.Ranged(what) }
func (c *counter) held(successors int)         { c.Held(successors) }
func (c *counter) add(o *counter)              { c.Add(o.Counter) }

func (c *counter) stats(m *Model) ([]report.EdgeStats, error) {
	return c.Stats(func(i int) string { return m.edges[i].describe() })
}
