package tracesamp

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// Distinct says which visited traces give a sample.
type Distinct int

const (
	// ByTrace gives a sample of every distinct trace.
	ByTrace Distinct = iota
	// ByStateSet gives a sample of the first trace visited of every distinct
	// state set, and leaves out the traces beginning with a later trace of a
	// state set already visited no deeper.
	ByStateSet
)

// ParseDistinct reads the name of a Distinct: trace or stateset.
func ParseDistinct(s string) (Distinct, error) {
	switch s {
	case "trace":
		return ByTrace, nil
	case "stateset":
		return ByStateSet, nil
	}
	return 0, fmt.Errorf("tracesamp.ParseDistinct: unknown distinct %q (want trace or stateset)", s)
}

// Select is a visit for a walk of s that hands emit the samples of the nodes
// it visits, as distinct says, and stops the walk when emit returns false.
func (s *Sampler) Select(distinct Distinct, emit func(trace []string) bool) Visit {
	return s.selectBy(distinct, func(n Node) bool { return emit(n.Trace) })
}

// Entry is an element of the alphabet a complement is taken against: an
// event written as a trace event is, a channel alone or with fields, standing
// for the edges whose event it is (tracechk.Matches).
type Entry struct {
	// Text is the entry as written, the event a sample ends in.
	Text string
}

// ParseEntry reads an alphabet entry written as a trace event is: a channel,
// then ?x or !x for each field, or ✓ (lts.Tick), termination.
func ParseEntry(text string) (Entry, error) {
	if text == lts.Tick {
		return Entry{Text: text}, nil
	}
	if err := tracechk.RefusePseudo(text); err != nil {
		return Entry{}, fmt.Errorf("tracesamp.ParseEntry: %w", err)
	}
	e, err := core.ParseEvent(text)
	if err != nil {
		return Entry{}, fmt.Errorf("tracesamp.ParseEntry: %w", err)
	}
	if channel, err := csdf.ParseChannel(e.Channel); err != nil || channel != e.Channel {
		return Entry{}, fmt.Errorf("tracesamp.ParseEntry: %q has no channel of its own: want a channel, an identifier other than tau, then ?x or !x for each field", text)
	}
	return Entry{Text: text}, nil
}

// Alphabet is tracechk.Alphabet of d as entries: its visible events, an
// event per shape named after its first edge, then ✓.
func Alphabet(d *core.Diagram) []Entry {
	events := tracechk.Alphabet(d)
	alphabet := make([]Entry, len(events))
	for i, e := range events {
		alphabet[i] = Entry{Text: e.Label()}
	}
	return alphabet
}

// AlphabetSource says where an alphabet comes from: the diagram's events
// (FromDiagram) or the entries given (Given). The zero AlphabetSource is
// neither, and Of panics on it.
type AlphabetSource struct {
	kind  alphabetKind
	given []Entry
}

// alphabetKind is the kind of an AlphabetSource; its zero is unset.
type alphabetKind int

const (
	alphabetUnset alphabetKind = iota
	alphabetFromDiagram
	alphabetGiven
)

// FromDiagram is the source of the diagram's events, as Alphabet gives them.
func FromDiagram() AlphabetSource { return AlphabetSource{kind: alphabetFromDiagram} }

// Given is the source of entries, an alphabet given.
func Given(entries []Entry) AlphabetSource {
	return AlphabetSource{kind: alphabetGiven, given: entries}
}

// Equal says whether a and o are the same source.
func (a AlphabetSource) Equal(o AlphabetSource) bool {
	return a.kind == o.kind && slices.Equal(a.given, o.given)
}

// GivenEntries are the entries of a source Given, and whether it is one.
func (a AlphabetSource) GivenEntries() ([]Entry, bool) {
	return a.given, a.kind == alphabetGiven
}

// Of is the alphabet the source gives for d.
func (a AlphabetSource) Of(d *core.Diagram) []Entry {
	switch a.kind {
	case alphabetFromDiagram:
		return Alphabet(d)
	case alphabetGiven:
		return a.given
	}
	panic("tracesamp: an AlphabetSource built by neither FromDiagram nor Given")
}

// SelectComplement is a visit for a walk of s that hands emit, for each
// sample of a visited node as Select takes it, the trace followed by each
// entry of alphabet, in order, that no state of the node's state set has an
// edge for: a trace the diagram does not have whatever its guards, since a
// guard only removes edges. A sample ending in ✓ has none, since nothing
// follows ✓ in a trace.
func (s *Sampler) SelectComplement(distinct Distinct, alphabet []Entry, emit func(trace []string) bool) Visit {
	return s.selectBy(distinct, func(n Node) bool {
		if tracechk.Ended(n.Trace) {
			return true
		}
		for _, a := range alphabet {
			if s.hasEdgeFor(n, a) {
				continue
			}
			if !emit(append(slices.Clone(n.Trace), a.Text)) {
				return false
			}
		}
		return true
	})
}

// hasEdgeFor says whether some state of n's state set has an edge
// for a (tracechk.Matches).
func (s *Sampler) hasEdgeFor(n Node, a Entry) bool {
	return len(s.g.After(n.States, a.Text)) > 0
}

// selectBy is Select with sample handing the node of a sample on.
func (s *Sampler) selectBy(distinct Distinct, sample func(Node) bool) Visit {
	if distinct != ByTrace && distinct != ByStateSet {
		panic(fmt.Sprintf("tracesamp: Distinct(%d) is neither ByTrace nor ByStateSet", distinct))
	}
	seenTraces := map[string]bool{}
	seenSets := map[string]int{}
	return func(n Node) Verdict {
		switch distinct {
		case ByStateSet:
			k := setKey(n)
			if depth, ok := seenSets[k]; ok {
				if depth <= len(n.Trace) {
					return Skip
				}
				seenSets[k] = len(n.Trace)
				return Go
			}
			seenSets[k] = len(n.Trace)
		case ByTrace:
			k := strings.Join(n.Trace, "\x00")
			if seenTraces[k] {
				return Go
			}
			seenTraces[k] = true
		}
		if !sample(n) {
			return Stop
		}
		return Go
	}
}

// setKey writes the state set of n canonically.
func setKey(n Node) string {
	return strings.Join(slices.Sorted(maps.Keys(n.States)), "\x00")
}
