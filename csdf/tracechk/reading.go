package tracechk

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Reading is what Check asks of the runs of a diagram for a trace to be one
// of it.
type Reading int

const (
	// ReadingMust takes a trace as one of the diagram when, after every
	// prefix, no stable state the diagram may be in refuses the next event:
	// an environment offering the events one at a time is guaranteed to have
	// each accepted.
	ReadingMust Reading = iota
	// ReadingMay takes a trace as one of the diagram when some run performs
	// it, tau edges followed silently: membership in its traces. A trace no
	// run performs with every guard true is none whatever the guards, since
	// a false guard only removes runs.
	ReadingMay
)

var readingNames = map[string]Reading{"must": ReadingMust, "may": ReadingMay}

// ParseReading reads a -reading spelling: must or may.
func ParseReading(s string) (Reading, error) {
	r, ok := readingNames[s]
	if !ok {
		return 0, fmt.Errorf("unknown reading %q (want must or may)", s)
	}
	return r, nil
}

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
// Mode is ReadingMust with ExpectPresent.
type Mode struct {
	reading Reading
	expect  Expect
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
			return Mode{}, errors.New("tracechk.NewMode: -expect absent needs -reading may: the must reading is no membership whose absence could be stated")
		}
	default:
		return Mode{}, fmt.Errorf("tracechk.NewMode: unknown expectation %d", expect)
	}
	return Mode{reading: reading, expect: expect}, nil
}

// Reading is the reading of the mode.
func (m Mode) Reading() Reading { return m.reading }

// Expect is what the mode expects of each trace.
func (m Mode) Expect() Expect { return m.expect }

// Equal says whether m and o are one mode.
func (m Mode) Equal(o Mode) bool { return m == o }

// Violated reports whether some result of d, checked under m, goes against
// what m expects for certain: under ExpectPresent, some trace is rejected or
// states a refusal the diagram cannot make, whatever the clauses; under
// ExpectAbsent, some trace is present with its refusals whatever the
// clauses, its condition of absence simplifying to false. A result that
// depends on the clauses is no violation; its report states the obligation.
func (m Mode) Violated(d *core.Diagram, results []Result) (bool, error) {
	switch m.expect {
	case ExpectPresent:
		return slices.ContainsFunc(results, func(r Result) bool { return !r.Accepted() }), nil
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
