package refusals

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
)

// Kind is which sets Failures pairs a trace with.
type Kind int

const (
	// Maximal pairs it with its maximal refusals (MaximalRefusals).
	Maximal Kind = iota
	// Complement pairs it with its minimal non-refusals
	// (MinimalNonRefusals).
	Complement
)

// Reason says why Failures gave fewer failures than there are sets, or none.
type Reason int

const (
	// Complete is a result with every set.
	Complete Reason = iota
	// NoStableState is a Maximal result with no failure: no state after the
	// trace is stable.
	NoStableState
	// OnlyEmptyRefusal is a Maximal result with no failure: every stable
	// state after the trace accepts the whole alphabet, and the empty
	// refusal cannot be written.
	OnlyEmptyRefusal
	// EveryRefusalNonFailure is a Complement result with no failure: no
	// state after the trace is stable, so the least non-refusal is empty,
	// which cannot be written.
	EveryRefusalNonFailure
	// NoNonFailure is a Complement result with no failure: a stable state
	// after the trace refuses the whole alphabet.
	NoNonFailure
	// Truncated is a result cut short by its bound on the failures.
	Truncated
)

// Bound is the most failures Failures gives: made by AtMost or Unbounded.
type Bound struct {
	max       int
	unbounded bool
}

// AtMost is the Bound of n failures.
func AtMost(n int) Bound { return Bound{max: n} }

// Unbounded is the Bound of every failure.
func Unbounded() Bound { return Bound{unbounded: true} }

// Max is the most failures b gives, bounded false when it is Unbounded.
func (b Bound) Max() (n int, bounded bool) { return b.max, !b.unbounded }

// cut is the first of sets b gives, and whether it left any out.
func (b Bound) cut(sets [][]string) ([][]string, bool) {
	if b.unbounded || len(sets) <= b.max {
		return sets, false
	}
	return sets[:b.max], true
}

// Failures are trace paired with each set of kind after it over alphabet,
// one failure each, its refusal after the whole trace: at most bound of
// them, in the order the sets are sorted in. Reason says
// why there is none. A trace d cannot perform with every guard true is
// refused (tracechk.StatesAfter).
func Failures(d *core.Diagram, trace []string, alphabet []string, kind Kind, bound Bound) ([]tracechk.Trace, Reason, error) {
	states, err := StableStates(d, trace)
	if err != nil {
		return nil, Complete, err
	}
	sets, reason := setsOf(d, states, alphabet, kind)
	if cut, truncated := bound.cut(sets); truncated {
		sets, reason = cut, Truncated
	}
	failures := make([]tracechk.Trace, 0, len(sets))
	for _, x := range sets {
		failures = append(failures, tracechk.Trace{Events: trace, Refusals: []tracechk.Refusal{{After: len(trace), Events: x}}})
	}
	return failures, reason, nil
}

// Explain says what r means to a reader, bound the bound of the sets a
// Truncated result was cut short at. Complete has nothing to say, and
// panics.
func (r Reason) Explain(bound Bound) string {
	switch r {
	case Truncated:
		n, _ := bound.Max()
		return fmt.Sprintf("the bound of %d cut short the sets after the trace", n)
	case NoStableState:
		return "no state after the trace is stable, so it has no failure"
	case OnlyEmptyRefusal:
		return "every stable state after the trace accepts the whole alphabet, and the empty refusal cannot be written"
	case EveryRefusalNonFailure:
		return "no state after the trace is stable, so every refusal is a non-failure, and the least, the empty one, cannot be written"
	case NoNonFailure:
		return "a stable state after the trace refuses the whole alphabet, so no refusal is a non-failure"
	}
	panic(fmt.Sprintf("refusals: no explanation of the reason %d", r))
}

// ValidAlphabet says why an element of alphabet cannot be listed in a
// refuse cell (tracechk.ValidRefuseEvent); nil when each can.
func ValidAlphabet(alphabet []tracesamp.Entry) error {
	for _, e := range alphabet {
		if err := tracechk.ValidRefuseEvent(e.Text); err != nil {
			return err
		}
	}
	return nil
}

// setsOf are the sets of kind of states that can be written, and why there
// is none.
func setsOf(d *core.Diagram, states []string, alphabet []string, kind Kind) ([][]string, Reason) {
	if kind == Complement {
		sets := MinimalNonRefusals(d, states, alphabet)
		switch {
		case sets == nil:
			return nil, NoNonFailure
		case len(sets[0]) == 0:
			return nil, EveryRefusalNonFailure
		}
		return sets, Complete
	}
	sets := MaximalRefusals(d, states, alphabet)
	switch {
	case sets == nil:
		return nil, NoStableState
	case len(sets[0]) == 0:
		return nil, OnlyEmptyRefusal
	}
	return sets, Complete
}
