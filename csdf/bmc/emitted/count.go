package emitted

import (
	"sync"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/edgestats"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// Count is what the code of a step tells of the work it does (--stats):
// each conjunct of its guard evaluated, its guard held, and each valuation
// after the step checked against its post.
type Count interface {
	Conjunct()
	Held()
	Checked()
}

// tally is the count of the steps of the edge i from one state, tried of
// the tuples of its fields: a model counting nothing tallies none
// (noTally), Counting's sums them (sumTally.step).
type tally func(i, tried int) stepTally

// stepTally is the count of the steps of an edge from one state: Count,
// what the code tells; offer, a tuple of fields offered to the guard of
// the edge e; took, the guard having held or not, of the successors it
// gave; and done, the end of the steps.
type stepTally interface {
	Count
	offer(e *Edge)
	took(e *Edge, successors int)
	done()
}

// noTally counts nothing.
func noTally(int, int) stepTally { return noStep{} }

type noStep struct{}

func (noStep) Conjunct()       {}
func (noStep) Held()           {}
func (noStep) Checked()        {}
func (noStep) offer(*Edge)     {}
func (noStep) took(*Edge, int) {}
func (noStep) done()           {}

// sumTally sums what the steps of a model counted, from any number of
// goroutines, each step counting on a counter of its own.
type sumTally struct {
	mu      sync.Mutex
	counter *edgestats.Counter
}

func newSumTally() *sumTally { return &sumTally{counter: edgestats.New()} }

func (t *sumTally) step(i int, tried int) stepTally {
	c := edgestats.New()
	c.Enter(i)
	c.Tried(tried)
	return &countedStep{sum: t, counter: c}
}

// stats is what the steps counted, the edge of an index named by
// describe.
func (t *sumTally) stats(describe func(i int) string) ([]report.EdgeStats, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.counter.Stats(describe)
}

// countedStep counts the steps of an edge from one state: the work the
// emitted model does, each tuple of the fields tried offered to the
// guard, none pruned.
type countedStep struct {
	sum     *sumTally
	counter *edgestats.Counter
	held    bool
}

func (s *countedStep) Conjunct() { s.counter.Conjunct() }
func (s *countedStep) Held()     { s.held = true }
func (s *countedStep) Checked()  { s.counter.Checked() }

// offer counts a tuple offered to the guard of e, and as ranged over
// their types the fields e receives that no input function gives ("?f").
func (s *countedStep) offer(e *Edge) {
	s.counter.Offered()
	s.held = false
	given := map[int]bool{}
	for _, g := range e.Given {
		for _, f := range g.Fields {
			given[f] = true
		}
	}
	for j, r := range e.Received {
		if !given[j] {
			s.counter.Ranged("?" + r.Name)
		}
	}
}

// took counts the guard of e held, when Held told it, with the successors
// it gave and the names left to choice ranged over their types ("x'").
func (s *countedStep) took(e *Edge, successors int) {
	if !s.held {
		return
	}
	s.counter.Held(successors)
	for _, c := range e.Chosen {
		s.counter.Ranged(c.Name + "'")
	}
}

func (s *countedStep) done() {
	s.counter.Leave()
	s.sum.mu.Lock()
	defer s.sum.mu.Unlock()
	s.sum.counter.Add(s.counter)
}
