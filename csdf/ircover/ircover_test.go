package ircover_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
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

const forked = "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> A\nA --> B : p\nA --> C : p\nC --> A : tau\n@enduml\n"

func TestUniverseListsEveryEdgeTheStartAndTheRefusals(t *testing.T) {
	// Setup
	d := read(t, forked)

	// Execute
	got := ircover.New(d).Universe()

	// Assert
	want := []cover.Key{
		{Criterion: "edge", Item: "A --> B : p (L6)"},
		{Criterion: "edge", Item: "A --> C : p (L7)"},
		{Criterion: "edge", Item: "C --> A : tau (L8)"},
		{Criterion: "start-end", Item: "[*] --> A (L5)"},
		{Criterion: "refusal", Item: "B refuses p"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestJudge(t *testing.T) {
	testCases := map[string]struct {
		Trace    []string
		WantAll  []cover.Key
		WantSome []cover.Key
	}{
		"an edge only some runs take is covered by some only": {
			Trace:    []string{"p"},
			WantAll:  []cover.Key{{Criterion: "start-end", Item: "[*] --> A (L5)"}},
			WantSome: []cover.Key{{Criterion: "edge", Item: "A --> B : p (L6)"}, {Criterion: "edge", Item: "A --> C : p (L7)"}},
		},
		"an edge every run takes is covered by all": {
			Trace:    []string{"p", "p"},
			WantAll:  []cover.Key{{Criterion: "edge", Item: "A --> C : p (L7)"}, {Criterion: "edge", Item: "C --> A : tau (L8)"}, {Criterion: "start-end", Item: "[*] --> A (L5)"}},
			WantSome: []cover.Key{{Criterion: "edge", Item: "A --> B : p (L6)"}},
		},
		"a trace with no run covers nothing": {
			Trace: []string{"q"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := read(t, forked)
			runs := tracechk.Runs(tracechk.MatchExact, d, tc.Trace)

			// Execute
			all, some := ircover.New(d).Judge(runs)

			// Assert
			if diff := cmp.Diff(tc.WantAll, all); diff != "" {
				t.Errorf("all: %s", diff)
			}
			if diff := cmp.Diff(tc.WantSome, some); diff != "" {
				t.Errorf("some: %s", diff)
			}
		})
	}
}

const ended = "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p\nB --> A : q\nB --> [*]\n@enduml\n"

func TestUniverseListsTheEdgesTheStartTheEndsAndTheRefusalsInThisOrder(t *testing.T) {
	// Setup
	d := read(t, ended)

	// Execute
	got := ircover.New(d).Universe()

	// Assert
	want := []cover.Key{
		{Criterion: "edge", Item: "A --> B : p (L5)"},
		{Criterion: "edge", Item: "B --> A : q (L6)"},
		{Criterion: "start-end", Item: "[*] --> A (L4)"},
		{Criterion: "start-end", Item: "B --> [*]"},
		{Criterion: "refusal", Item: "A refuses q"},
		{Criterion: "refusal", Item: "B refuses p"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestJudgeStartEnd(t *testing.T) {
	testCases := map[string]struct {
		Trace   []string
		WantAll []cover.Key
	}{
		"a run ending in a state with an end edge covers it and the start": {
			Trace: []string{"p"},
			WantAll: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (L5)"},
				{Criterion: "start-end", Item: "[*] --> A (L4)"},
				{Criterion: "start-end", Item: "B --> [*]"},
			},
		},
		"a run ending elsewhere covers the start only": {
			Trace: []string{"p", "q"},
			WantAll: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (L5)"},
				{Criterion: "edge", Item: "B --> A : q (L6)"},
				{Criterion: "start-end", Item: "[*] --> A (L4)"},
			},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := read(t, ended)
			runs := tracechk.Runs(tracechk.MatchExact, d, tc.Trace)

			// Execute
			all, some := ircover.New(d).Judge(runs)

			// Assert
			if diff := cmp.Diff(tc.WantAll, all); diff != "" {
				t.Errorf("all: %s", diff)
			}
			if some != nil {
				t.Errorf("some: want none, got %v", some)
			}
		})
	}
}

func TestUniverseListsWhatEachStableStateRefuses(t *testing.T) {
	// Setup
	d := read(t, "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> A\nA --> B : in?k\nB --> C : tau\nC --> A : out\nC --> C : in?j\nnote as channels\n  channel in : Nat\nend note\n@enduml\n")

	// Execute
	got := ircover.New(d).Universe()

	// Assert
	var refusals []cover.Key
	for _, k := range got {
		if k.Criterion == "refusal" {
			refusals = append(refusals, k)
		}
	}
	want := []cover.Key{
		{Criterion: "refusal", Item: "A refuses out"},
	}
	if diff := cmp.Diff(want, refusals); diff != "" {
		t.Error(diff)
	}
}
