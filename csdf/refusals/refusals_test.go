package refusals_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/refusals"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func read(t *testing.T, src string) *core.Diagram {
	t.Helper()
	d, err := step2test.Read(src)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// choice goes from A by tau to B or to C, B goes on by a and C by b: an
// internal choice between a and b.
const choice = "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\nstate \"E\" as E\n[*] --> A\nA --> B : tau\nA --> C : tau\nB --> D : a\nC --> E : b\n@enduml\n"

func TestStableStatesAreTheStatesWithNoTauEdgeAfterTheTrace(t *testing.T) {
	testCases := map[string]struct {
		Trace []string
		Want  []string
	}{
		"the empty trace leaves the internal choice made": {Trace: []string{}, Want: []string{"B", "C"}},
		"a leads to D": {Trace: []string{"a"}, Want: []string{"D"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := read(t, choice)

			// Execute
			got, err := refusals.StableStates(tracechk.MatchExact, d, tc.Trace)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestStableStatesRefusesANonTraceNamingTheEventNoStateCanPerform(t *testing.T) {
	// Setup
	d := read(t, choice)

	// Execute
	_, err := refusals.StableStates(tracechk.MatchExact, d, []string{"a", "b"})

	// Assert
	if err == nil {
		t.Fatal("want an error")
	}
	if diff := cmp.Diff(`not a trace even with every guard true: no state the diagram may be in after 1 events has an edge for "b"`, err.Error()); diff != "" {
		t.Error(diff)
	}
}

// shapes goes from I by c?x to A or by c?y to B, then from A by d or from B
// by d and e: a refusal of A is one of B too.
const shapes = "@startuml\nstate \"I\" as I\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> I\nI --> A : c?x\nI --> B : c?y\nA --> C : d\nB --> C : d\nB --> C : e\nnote as channels\n  channel c : T\nend note\n@enduml\n"

func TestMaximalRefusalsAreTheSubsetMaximalRefusalsOfTheStates(t *testing.T) {
	testCases := map[string]struct {
		Diagram  string
		States   []string
		Alphabet []string
		Want     [][]string
	}{
		"an internal choice refuses either side": {
			Diagram:  choice,
			States:   []string{"B", "C"},
			Alphabet: []string{"a", "b"},
			Want:     [][]string{{"a"}, {"b"}},
		},
		"a refusal within another is not maximal": {
			Diagram:  shapes,
			States:   []string{"A", "B"},
			Alphabet: []string{"c?k", "d", "e"},
			Want:     [][]string{{"c?k", "e"}},
		},
		"a state accepting the whole alphabet refuses nothing": {
			Diagram:  choice,
			States:   []string{"B"},
			Alphabet: []string{"a"},
			Want:     [][]string{{}},
		},
		"no state, no refusal": {
			Diagram:  choice,
			States:   nil,
			Alphabet: []string{"a"},
			Want:     nil,
		},
		"a deadlock refuses everything": {
			Diagram:  choice,
			States:   []string{"D"},
			Alphabet: []string{"a", "b"},
			Want:     [][]string{{"a", "b"}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := read(t, tc.Diagram)

			// Execute
			got := refusals.MaximalRefusals(tracechk.MatchExact, d, tc.States, tc.Alphabet)

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// fork goes from A by tau to B, C or D: B accepts a or b, C accepts b or c,
// and D accepts a or c.
const fork = "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\nstate \"E\" as E\n[*] --> A\nA --> B : tau\nA --> C : tau\nA --> D : tau\nB --> E : a\nB --> E : b\nC --> E : b\nC --> E : c\nD --> E : a\nD --> E : c\n@enduml\n"

func TestMinimalNonRefusalsAreTheMinimalSetsMeetingWhatEveryStateAccepts(t *testing.T) {
	testCases := map[string]struct {
		Diagram  string
		States   []string
		Alphabet []string
		Want     [][]string
	}{
		"an internal choice cannot refuse both sides": {
			Diagram:  choice,
			States:   []string{"B", "C"},
			Alphabet: []string{"a", "b"},
			Want:     [][]string{{"a", "b"}},
		},
		"each pair meets every acceptance": {
			Diagram:  fork,
			States:   []string{"B", "C", "D"},
			Alphabet: []string{"a", "b", "c"},
			Want:     [][]string{{"a", "b"}, {"a", "c"}, {"b", "c"}},
		},
		"an event every state accepts is a non-refusal alone": {
			Diagram:  shapes,
			States:   []string{"A", "B"},
			Alphabet: []string{"c?k", "d", "e"},
			Want:     [][]string{{"d"}},
		},
		"a state refusing the whole alphabet leaves no non-refusal": {
			Diagram:  choice,
			States:   []string{"B", "D"},
			Alphabet: []string{"a", "b"},
			Want:     nil,
		},
		"with no state even the empty set is a non-refusal": {
			Diagram:  choice,
			States:   nil,
			Alphabet: []string{"a"},
			Want:     [][]string{{}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := read(t, tc.Diagram)

			// Execute
			got := refusals.MinimalNonRefusals(tracechk.MatchExact, d, tc.States, tc.Alphabet)

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
