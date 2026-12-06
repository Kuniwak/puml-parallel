package report

import "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"

// DefaultMaxStates is csdfirbmc's bound on the states a walk adds, the
// default of the --max-states of csdfirbmc go and of the Go driver.
const DefaultMaxStates = 100_000

// Result is what a walk found: the number of states it added, whether the
// bound stopped it adding more, the states with no way out that cannot
// end, the invariants broken at a state, each state at most once per
// invariant, the states with no way out that a value beyond a sample
// gives one, and the steps whose guard held but whose post admitted no
// successor; the variables the cone of influence left out, in order;
// and, with explore.Options.Stats, what each edge took, the most valuations
// checked first, then in the diagram's order.
type Result struct {
	States       int
	Truncated    bool
	Deadlocks    []Finding
	BoundReached []BoundReached
	Violations   []Violation
	EmptyPosts   int
	LeftOut      []string
	// Removed are the variables each pass removed from the diagram, by the
	// pass's name (core.Diagram.Removed): not in the model, rather than
	// absent; nil when no pass says so.
	Removed map[string][]string
	Stats   []EdgeStats
}

// Found says the walk found a deadlock or a broken invariant, what
// csdfirbmc fails by (exit 1).
func (r *Result) Found() bool { return len(r.Deadlocks) > 0 || len(r.Violations) > 0 }

// EdgeStats is what the walk took at an edge (csdfbmc/explore.py,
// EdgeStats): Edge names it and Index is its place among the diagram's
// edges, from 0, which tells apart edges named alike; Tried, the values of its fields in the full product the
// walk ranges over; Pruned, those of them dropped without being offered;
// GuardEvaluated, the conjuncts of its guard evaluated, each up to the
// first false; PrunedBy, how many of Pruned each kind of pruning step
// dropped, by its kind (PrunedEdge, PrunedDrawn, or the kind of the
// conjunct that rejected them), only kinds that dropped some;
// GuardHeld, the values the whole guard held of; Checked, the
// valuations after the step checked against its post; Successors, the
// successors they gave; Ranged, what nothing determined, which ranged
// over its type, a field as ?name and a value after the step as name',
// in order.
type EdgeStats struct {
	Edge           string
	Index          int
	Tried          int
	Pruned         int
	PrunedBy       map[string]int
	GuardEvaluated int
	GuardHeld      int
	Checked        int
	Successors     int
	Ranged         []string
}

// BoundReached is a state with no way out that a value beyond a sample
// gives one: Witness is the step those values enable, as taken, or "the
// end edge".
type BoundReached struct {
	Witness string
	Finding
}

// Finding is a state the walk found: its control state, the values of its
// variables in declaration order and of the ghosts in order, and the
// events, as taken, from a start state to it as the walk first reached it.
type Finding struct {
	State  string
	Values []*value.Value
	Ghosts []*value.Value
	Trace  []string
}

// Violation is an invariant broken at a state.
type Violation struct {
	Invariant string
	Finding
}

// The kinds of pruning step EdgeStats.PrunedBy counts besides the kinds
// of conjuncts: PrunedEdge, an edge dropped as a whole, before its fields
// range, by a test of the state no value of them passes (planner.dead);
// PrunedDrawn, the values a level drawn from the keys or entries of a map
// leaves out; the valuations of an input function leave out none of what
// tried counts.
const (
	PrunedEdge  = "edge"
	PrunedDrawn = "drawn"
)
