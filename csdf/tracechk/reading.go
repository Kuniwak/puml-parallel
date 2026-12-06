package tracechk

import "fmt"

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
	// ExpectMember expects the trace, with each of its refusals, to be one
	// of the diagram.
	ExpectMember Expect = iota
	// ExpectAbsent expects the trace with its refusals not to be one of the
	// diagram: the trace is no trace of it, or some refusal no failure of its
	// prefix. It reads results of ReadingMay, under which both are
	// memberships.
	ExpectAbsent
)

var expectNames = map[string]Expect{"member": ExpectMember, "absent": ExpectAbsent}

// ParseExpect reads an -expect spelling: member or absent.
func ParseExpect(s string) (Expect, error) {
	e, ok := expectNames[s]
	if !ok {
		return 0, fmt.Errorf("unknown expectation %q (want member or absent)", s)
	}
	return e, nil
}
