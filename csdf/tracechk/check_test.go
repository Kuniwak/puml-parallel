package tracechk_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestRefusingStatesRefusesAPrefixTheDiagramCannotPerform(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader("@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p\n' CSDF-POST-MODE predicate\n@enduml\n"))

	// Execute
	_, _, _, err := tracechk.RefusingStates(d, []string{"q"}, []string{"p"})

	// Assert
	if err == nil {
		t.Fatal("want an error for a prefix the diagram cannot perform, got none")
	}
}

func TestLabel(t *testing.T) {
	testCases := map[string]struct {
		Event core.Event
		Want  string
	}{
		"no field":             {core.Event{Channel: "tick"}, "tick"},
		"a received field":     {core.Event{Channel: "in", Fields: []core.Field{{Name: "k"}}}, "in?k"},
		"a sent field alone":   {core.Event{Channel: "out", Fields: []core.Field{{Send: true, Name: "n"}}}, "out!n"},
		"both, in their order": {core.Event{Channel: "swap", Fields: []core.Field{{Name: "item"}, {Send: true, Name: "back"}}}, "swap?item!back"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			if got := tc.Event.Label(); got != tc.Want {
				t.Errorf("Label = %q, want %q", got, tc.Want)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	type testCase struct {
		Diagram string
		Trace   []string
		// WantSteps is the accepted result, of the edges of the diagram in
		// order; nil when the trace is wanted unperformed.
		WantSteps       func(es []core.Edge) []tracechk.Step
		WantUnperformed *tracechk.Unperformed
	}

	linear := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x ; g1 ; p1\nb --> a : y ; g2 ; p2\n' CSDF-POST-MODE predicate\n@enduml\n"
	forked := "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A\nA --> B : p\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n"
	tauThenX := "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : tau ; gt ; pt\nb --> c : x\n' CSDF-POST-MODE predicate\n@enduml\n"
	tauCycle := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : tau\nb --> a : tau\na --> a : x\nb --> b : x\n' CSDF-POST-MODE predicate\n@enduml\n"
	insert := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : insert?coin\nnote as channels\n  channel insert : coin\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"
	ends := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x\nb --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n"

	testCases := map[string]testCase{
		"a linear trace is accepted with one path per prefix": {
			Diagram: linear, Trace: []string{"x", "y"},
			WantSteps: func(es []core.Edge) []tracechk.Step {
				return []tracechk.Step{
					{Index: 0, Event: "x", Paths: []tracechk.PrefixPath{{Dst: "a", Next: []core.Edge{es[0]}}}},
					{Index: 1, Event: "y", Paths: []tracechk.PrefixPath{{Path: tracechk.Path{es[0]}, Dst: "b", Next: []core.Edge{es[1]}}}},
				}
			},
		},
		"the empty trace is accepted with no steps": {
			Diagram:   linear,
			WantSteps: func([]core.Edge) []tracechk.Step { return []tracechk.Step{} },
		},
		"an event no edge carries is rejected there": {
			Diagram: linear, Trace: []string{"x", "w", "y"},
			WantUnperformed: &tracechk.Unperformed{Index: 1, Event: "w", States: []string{"b"}, Enabled: []string{"y"}},
		},
		"a nondeterministic branch that refuses the next event is a path with no edge out": {
			// After p the diagram may be in B, which is stable and cannot do q:
			// (<p>, {q}) is a failure, even though C can do q.
			Diagram: forked, Trace: []string{"p", "q"},
			WantSteps: func(es []core.Edge) []tracechk.Step {
				return []tracechk.Step{
					{Index: 0, Event: "p", Paths: []tracechk.PrefixPath{{Dst: "A", Next: []core.Edge{es[0], es[1]}}}},
					{Index: 1, Event: "q", Paths: []tracechk.PrefixPath{
						{Path: tracechk.Path{es[0]}, Dst: "B"},
						{Path: tracechk.Path{es[1]}, Dst: "C", Next: []core.Edge{es[2]}},
					}},
				}
			},
		},
		"an unstable state does not refuse: the tau edge is part of the path": {
			Diagram: tauThenX, Trace: []string{"x"},
			WantSteps: func(es []core.Edge) []tracechk.Step {
				return []tracechk.Step{{Index: 0, Event: "x", Paths: []tracechk.PrefixPath{
					{Dst: "a", Taus: []core.Edge{es[0]}},
					{Path: tracechk.Path{es[0]}, Dst: "b", Next: []core.Edge{es[1]}},
				}}}
			},
		},
		"a tau cycle yields finitely many paths": {
			Diagram: tauCycle, Trace: []string{"x"},
			WantSteps: func(es []core.Edge) []tracechk.Step {
				return []tracechk.Step{{Index: 0, Event: "x", Paths: []tracechk.PrefixPath{
					{Dst: "a", Taus: []core.Edge{es[0]}, Next: []core.Edge{es[2]}},
					{Path: tracechk.Path{es[0]}, Dst: "b", Taus: []core.Edge{es[1]}, Next: []core.Edge{es[3]}},
				}}}
			},
		},
		"a channel alone is not an event with fields": {
			Diagram: insert, Trace: []string{"insert"},
			WantUnperformed: &tracechk.Unperformed{Index: 0, Event: "insert", States: []string{"a"}, Enabled: []string{"insert?coin"}},
		},
		"✓ from a state with an end edge is performed": {
			Diagram: ends, Trace: []string{"x", "✓"},
			WantSteps: func(es []core.Edge) []tracechk.Step {
				tick := core.Edge{Src: "b", Dst: core.Omega, Event: core.Event{Channel: "✓"}, Drawn: []core.Position{{File: "test.puml", Line: 6}}}
				return []tracechk.Step{
					{Index: 0, Event: "x", Paths: []tracechk.PrefixPath{{Dst: "a", Next: []core.Edge{es[0]}}}},
					{Index: 1, Event: "✓", Paths: []tracechk.PrefixPath{{Path: tracechk.Path{es[0]}, Dst: "b", Next: []core.Edge{tick}}}},
				}
			},
		},
		"✓ from a state with no end edge is not performed": {
			Diagram: ends, Trace: []string{"✓"},
			WantUnperformed: &tracechk.Unperformed{Index: 0, Event: "✓", States: []string{"a"}, Enabled: []string{"x"}},
		},
		"a state with an end edge performs no visible event": {
			Diagram: ends, Trace: []string{"x", "x"},
			WantUnperformed: &tracechk.Unperformed{Index: 1, Event: "x", States: []string{"b"}, Enabled: []string{"✓"}},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram))

			// Execute
			result := tracechk.Check(tracechk.ReadingMust, d, tracechk.Trace{Events: tc.Trace})

			// Assert
			if tc.WantSteps != nil {
				if result.Unperformed != nil {
					t.Fatalf("want accepted, got %#v", result.Unperformed)
				}
				if diff := cmp.Diff(tc.WantSteps(d.Edges), result.Steps); diff != "" {
					t.Error(diff)
				}
				return
			}
			if result.Steps != nil {
				t.Errorf("want no steps, got %#v", result.Steps)
			}
			if diff := cmp.Diff(tc.WantUnperformed, result.Unperformed); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// edge is the edge of d from src to dst, written "src --> dst"; the test
// fails when d has none.
func edge(t *testing.T, d *core.Diagram, srcDst string) core.Edge {
	t.Helper()
	for _, e := range d.Edges {
		if e.Src+" --> "+e.Dst == srcDst {
			return e
		}
	}
	t.Fatalf("no edge %s", srcDst)
	return core.Edge{}
}

func TestCheckRefusals(t *testing.T) {
	type testCase struct {
		Reading    tracechk.Reading
		Diagram    string
		Trace      tracechk.Trace
		WantResult func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result
	}

	forked := "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A\nA --> B : p\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n"
	tauThenX := "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : tau\nb --> c : x\n' CSDF-POST-MODE predicate\n@enduml\n"
	guardedRefusal := "@startuml\nstate \"A\" as A\nA : n ; n\nstate \"B\" as B\nB : n ; n\nstate \"E\" as E\nE : n ; n\nstate \"F\" as F\n[*] --> A : $n' = 0\nA --> B : p ; $n = 1 ; @eq(n', n)\nA --> E : p ; ; @eq(n', n)\nE --> F : q ; $n > 5\n' CSDF-POST-MODE predicate\n@enduml\n"

	testCases := map[string]testCase{
		"a refusal at the start by the stable start state": {
			Reading: tracechk.ReadingMust,
			Diagram: forked,
			Trace:   tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"q"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMust, Steps: []tracechk.Step{}, Runs: []tracechk.Path{nil}, Refused: []tracechk.RefusalStep{
					{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{{Dst: "A"}}},
				}}
			},
		},
		"a refusal one nondeterministic branch makes is consistent, along the paths to it": {
			Reading: tracechk.ReadingMust,
			Diagram: forked,
			Trace:   tracechk.Trace{Events: []string{"p"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				ab, ac := edge(t, d, "A --> B"), edge(t, d, "A --> C")
				return tracechk.Result{
					Trace: tr, Reading: tracechk.ReadingMust,
					Steps: []tracechk.Step{{Index: 0, Event: "p", Paths: []tracechk.PrefixPath{{Dst: "A", Next: []core.Edge{ab, ac}}}}},
					Runs:  []tracechk.Path{{ab}, {ac}},
					Refused: []tracechk.RefusalStep{
						{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{{Path: tracechk.Path{ab}, Dst: "B"}}},
					},
				}
			},
		},
		"a refusal no stable state makes is inconsistent": {
			Reading: tracechk.ReadingMust,
			Diagram: forked,
			Trace:   tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"q", "p"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMust, Unrefused: &tracechk.Unrefused{
					Refusal: tr.Refusals[0], States: []string{"A"}, Stable: []string{"A"},
				}}
			},
		},
		"an unstable state refuses nothing: the refusal is by the stable state after tau": {
			Reading: tracechk.ReadingMust,
			Diagram: tauThenX,
			Trace:   tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"x"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMust, Unrefused: &tracechk.Unrefused{
					Refusal: tr.Refusals[0], States: []string{"a", "b"}, Stable: []string{"b"},
				}}
			},
		},
		"a refusal only a guarded edge blocks is not shown, with the edge that would have to be disabled": {
			Reading: tracechk.ReadingMust,
			Diagram: "@startuml\nstate \"A\" as A\nA : n ; n\nstate \"B\" as B\n[*] --> A : $n' = 0\nA --> B : q ; $n = 0\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"q"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMust, Steps: []tracechk.Step{}, Runs: []tracechk.Path{nil}, Refused: []tracechk.RefusalStep{
					{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{{Dst: "A", Blockers: []core.Edge{edge(t, d, "A --> B")}}}},
				}}
			},
		},
		"a refusal an edge with a post but no guard blocks is not shown, not rejected": {
			Reading: tracechk.ReadingMust,
			Diagram: "@startuml\nstate \"A\" as A\nstate \"B\" as B\nB : n ; n\n[*] --> A\nA --> B : q ; ; $n' = 0\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"q"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMust, Steps: []tracechk.Step{}, Runs: []tracechk.Path{nil}, Refused: []tracechk.RefusalStep{
					{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{{Dst: "A", Blockers: []core.Edge{edge(t, d, "A --> B")}}}},
				}}
			},
		},
		"a state only a guarded tau makes unstable may be stable, so the refusal is not shown": {
			Reading: tracechk.ReadingMust,
			Diagram: "@startuml\nstate \"A\" as A\nA : n ; n\nstate \"B\" as B\nstate \"C\" as C\n[*] --> A : $n' = 0\nA --> B : tau ; $n = 0\nB --> C : x\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"x"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMust, Steps: []tracechk.Step{}, Runs: []tracechk.Path{nil}, Refused: []tracechk.RefusalStep{
					{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{{Dst: "A", Blockers: []core.Edge{edge(t, d, "A --> B")}}}},
				}}
			},
		},
		"the stable state after tau refuses what it has no edge for": {
			Reading: tracechk.ReadingMust,
			Diagram: tauThenX,
			Trace:   tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"y"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMust, Steps: []tracechk.Step{}, Runs: []tracechk.Path{nil}, Refused: []tracechk.RefusalStep{
					{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{{Path: tracechk.Path{edge(t, d, "a --> b")}, Dst: "b"}}},
				}}
			},
		},
		"a trace one nondeterministic branch performs is accepted with the runs performing it": {
			Reading: tracechk.ReadingMay,
			Diagram: forked,
			Trace:   tracechk.Trace{Events: []string{"p", "q"}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMay, Runs: []tracechk.Path{
					{edge(t, d, "A --> C"), edge(t, d, "C --> D")},
				}}
			},
		},
		"an event no state the diagram may be in has an edge for rejects the trace, with no path to make it conditional": {
			Reading: tracechk.ReadingMay,
			Diagram: "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : tau\na --> c : y\nb --> c : x\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   tracechk.Trace{Events: []string{"z"}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMay, Unperformed: &tracechk.Unperformed{
					Index: 0, Event: "z", States: []string{"a", "b"}, Enabled: []string{"x", "y"},
				}}
			},
		},
		"each refusal is a failure of its own prefix, though the must reading would reject the trace": {
			Reading: tracechk.ReadingMay,
			Diagram: forked,
			Trace: tracechk.Trace{Events: []string{"p", "q"}, Refusals: []tracechk.Refusal{
				{After: 1, Events: []string{"q"}},
				{After: 2, Events: []string{"p", "q"}},
			}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				ab, ac, cd := edge(t, d, "A --> B"), edge(t, d, "A --> C"), edge(t, d, "C --> D")
				return tracechk.Result{
					Trace: tr, Reading: tracechk.ReadingMay,
					Runs: []tracechk.Path{{ac, cd}},
					Refused: []tracechk.RefusalStep{
						{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{{Path: tracechk.Path{ab}, Dst: "B"}}},
						{Refusal: tr.Refusals[1], Paths: []tracechk.RefusalPath{{Path: tracechk.Path{ac, cd}, Dst: "D"}}},
					},
				}
			},
		},
		"a state an edge for the events leaves only under a guard may refuse them, beside the state that refuses them with every guard true": {
			Reading: tracechk.ReadingMay,
			Diagram: guardedRefusal,
			Trace:   tracechk.Trace{Events: []string{"p"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				ab, ae := edge(t, d, "A --> B"), edge(t, d, "A --> E")
				return tracechk.Result{
					Trace: tr, Reading: tracechk.ReadingMay,
					Runs: []tracechk.Path{{ab}, {ae}},
					Refused: []tracechk.RefusalStep{{Refusal: tr.Refusals[0], Paths: []tracechk.RefusalPath{
						{Path: tracechk.Path{ab}, Dst: "B"},
						{Path: tracechk.Path{ae}, Dst: "E", Blockers: []core.Edge{edge(t, d, "E --> F")}},
					}}},
				}
			},
		},
		"under the may reading, a refusal no state can make whatever its guards is rejected": {
			Reading: tracechk.ReadingMay,
			Diagram: forked,
			Trace:   tracechk.Trace{Events: []string{"p", "q"}, Refusals: []tracechk.Refusal{{After: 2, Events: []string{"r"}}, {After: 0, Events: []string{"p"}}}},
			WantResult: func(t *testing.T, d *core.Diagram, tr tracechk.Trace) tracechk.Result {
				return tracechk.Result{Trace: tr, Reading: tracechk.ReadingMay, Unrefused: &tracechk.Unrefused{
					Refusal: tr.Refusals[1], States: []string{"A"}, Stable: []string{"A"},
				}}
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram))

			// Execute
			got := tracechk.Check(tc.Reading, d, tc.Trace)

			// Assert
			if diff := cmp.Diff(tc.WantResult(t, d, tc.Trace), got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
