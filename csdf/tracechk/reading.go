package tracechk

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Reading is what Check asks of the runs of a diagram for a trace to be one
// of it.
type Reading int

const (
	// readingUnset is no reading: the zero Reading, refused by NewMode and
	// Check.
	readingUnset Reading = iota
	// ReadingMust requires of the diagram that it perform the trace and,
	// after every prefix, that no stable state it may be in refuse the next
	// event: an environment offering the events one at a time is then
	// guaranteed to have each accepted.
	ReadingMust
	// ReadingMay takes a trace as one of the diagram when some run performs
	// it, tau edges followed silently: membership in its traces. A trace no
	// run performs with every guard true is none whatever the guards, since
	// a false guard only removes runs.
	ReadingMay
)

// Expect is what a report expects of a trace with its refusals.
type Expect int

const (
	// ExpectPresent expects the trace, with each of its refusals, to be one
	// of the diagram.
	ExpectPresent Expect = iota
	// ExpectAbsent expects the trace with its refusals not to be one of the
	// diagram: the trace is no trace of it, or some refusal no failure of its
	// prefix. It reads results of ReadingMay, under which both are
	// memberships.
	ExpectAbsent
)

var expectNames = map[string]Expect{"present": ExpectPresent, "absent": ExpectAbsent}

// ParseExpect reads an -expect spelling: present or absent.
func ParseExpect(s string) (Expect, error) {
	e, ok := expectNames[s]
	if !ok {
		return 0, fmt.Errorf("unknown expectation %q (want present or absent)", s)
	}
	return e, nil
}

// Mode is a reading together with what is expected of each trace under it.
// It is built by NewMode, which refuses absence under ReadingMust; the zero
// Mode has no reading, and using it panics.
type Mode struct {
	reading Reading
	expect  Expect
}

// ErrAbsentUnderMust is NewMode's refusal of ExpectAbsent under ReadingMust.
var ErrAbsentUnderMust = errors.New("absence cannot be expected under the must reading, which is a requirement on the diagram rather than a membership")

// noInternalRefusal is the spelling of the requirement the must reading
// checks: the diagram never refuses the next event of a trace by internal
// choice.
const noInternalRefusal = "no-internal-refusal"

// ParseRequirement reads the requirement a trace is checked under: none,
// written "", for ReadingMay, or "no-internal-refusal" for ReadingMust.
func ParseRequirement(s string) (Reading, error) {
	switch s {
	case "":
		return ReadingMay, nil
	case noInternalRefusal:
		return ReadingMust, nil
	default:
		return readingUnset, fmt.Errorf("unknown requirement %q (want %s)", s, noInternalRefusal)
	}
}

// MustNewMode is NewMode's mode of reading and expect, panicking on its
// error, for a reading and an expectation fixed in the code.
func MustNewMode(reading Reading, expect Expect) Mode {
	m, err := NewMode(reading, expect)
	if err != nil {
		panic(err)
	}
	return m
}

// NewMode is the mode of reading and expect. ExpectAbsent needs ReadingMay:
// the must reading is no membership whose absence could be stated.
func NewMode(reading Reading, expect Expect) (Mode, error) {
	switch reading {
	case ReadingMust, ReadingMay:
	default:
		return Mode{}, fmt.Errorf("tracechk.NewMode: unknown reading %d", reading)
	}
	switch expect {
	case ExpectPresent:
	case ExpectAbsent:
		if reading != ReadingMay {
			return Mode{}, fmt.Errorf("tracechk.NewMode: %w", ErrAbsentUnderMust)
		}
	default:
		return Mode{}, fmt.Errorf("tracechk.NewMode: unknown expectation %d", expect)
	}
	return Mode{reading: reading, expect: expect}, nil
}

// Reading is the reading of the mode.
func (m Mode) Reading() Reading { return m.valid().reading }

// Expect is what the mode expects of each trace.
func (m Mode) Expect() Expect { return m.valid().expect }

// valid is m, which NewMode built; the zero Mode panics.
func (m Mode) valid() Mode {
	if m.reading == readingUnset {
		panic("tracechk: a Mode not built by NewMode")
	}
	return m
}

// Equal says whether m and o are one mode.
func (m Mode) Equal(o Mode) bool { return m == o }

// Violated reports whether some result of d, checked under m, goes against
// what m expects for certain: under ExpectPresent, some trace is rejected or
// states a refusal the diagram cannot make, or, under ReadingMust, reaches a
// state refusing its next event along a path with no clause, whatever the
// clauses; under
// ExpectAbsent, some trace is present with its refusals whatever the
// clauses, its condition of absence simplifying to false. A result that
// depends on the clauses is no violation; its report states the obligation.
func (m Mode) Violated(d *core.Diagram, results []Result) (bool, error) {
	switch m.Expect() {
	case ExpectPresent:
		for _, r := range results {
			if !r.Accepted() {
				return true, nil
			}
			failing, err := refusesWhateverClauses(d, r)
			if err != nil {
				return false, fmt.Errorf("tracechk.Mode.Violated: %w", err)
			}
			if failing {
				return true, nil
			}
		}
		return false, nil
	case ExpectAbsent:
		for _, r := range results {
			certain, err := presentWhateverClauses(d, r)
			if err != nil {
				return false, fmt.Errorf("tracechk.Mode.Violated: %w", err)
			}
			if certain {
				return true, nil
			}
		}
		return false, nil
	default:
		panic(fmt.Sprintf("tracechk.Mode.Violated: unknown expectation %d", m.expect))
	}
}
