package ircover_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

const (
	forked  = "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> A\nA --> B : p\nA --> C : p\nC --> A : tau\n' CSDF-POST-MODE predicate\n@enduml\n"
	ended   = "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> A\nA --> B : p\nB --> A : q\nA --> C : r\nC --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n"
	twoEnds = "@startuml\nstate \"A\" as A\nstate \"C\" as C\n[*] --> A\nA --> C : r\nC --> [*]\nC --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n"
	refuser = "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> A\nA --> B : in?k\nB --> C : tau\nC --> A : out\nC --> C : in?j\nnote as channels\n  channel in : Nat\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"
)

func TestUniverse(t *testing.T) {
	testCases := map[string]struct {
		Diagram func(t *testing.T) *core.Diagram
		Want    []cover.Key
	}{
		"every edge, then the start, then what each stable state refuses, ✓ last": {
			Diagram: reading(forked),
			Want: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"},
				{Criterion: "edge", Item: "A --> C : p (test.puml:L7)"},
				{Criterion: "edge", Item: "C --> A : tau (test.puml:L8)"},
				{Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "B refuses p"},
				{Criterion: "refusal", Item: "B refuses ✓"},
			},
		},
		"the end edges follow the start, and a state with one refuses every visible event but not ✓": {
			Diagram: reading(ended),
			Want: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"},
				{Criterion: "edge", Item: "B --> A : q (test.puml:L7)"},
				{Criterion: "edge", Item: "A --> C : r (test.puml:L8)"},
				{Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Criterion: "start-end", Item: "C --> [*] (test.puml:L9)"},
				{Criterion: "refusal", Item: "A refuses q"},
				{Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "B refuses p"},
				{Criterion: "refusal", Item: "B refuses r"},
				{Criterion: "refusal", Item: "B refuses ✓"},
				{Criterion: "refusal", Item: "C refuses p"},
				{Criterion: "refusal", Item: "C refuses q"},
				{Criterion: "refusal", Item: "C refuses r"},
			},
		},
		"each end edge is its own item, named by its line": {
			Diagram: reading(twoEnds),
			Want: []cover.Key{
				{Criterion: "edge", Item: "A --> C : r (test.puml:L5)"},
				{Criterion: "start-end", Item: "[*] --> A (test.puml:L4)"},
				{Criterion: "start-end", Item: "C --> [*] (test.puml:L6)"},
				{Criterion: "start-end", Item: "C --> [*] (test.puml:L7)"},
				{Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "C refuses r"},
			},
		},
		"an end edge with no line is named by its index": {
			Diagram: linelessEnds,
			Want: []cover.Key{
				{Criterion: "edge", Item: "A --> C : r (test.puml:L5)"},
				{Criterion: "start-end", Item: "[*] --> A (test.puml:L4)"},
				{Criterion: "start-end", Item: "C --> [*] (#0)"},
				{Criterion: "start-end", Item: "C --> [*] (#1)"},
				{Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "C refuses r"},
			},
		},
		"an edge with no line is named by its index": {
			Diagram: lineless,
			Want: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (#0)"},
				{Criterion: "edge", Item: "A --> B : p (#1)"},
				{Criterion: "start-end", Item: "[*] --> A"},
				{Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "B refuses p"},
				{Criterion: "refusal", Item: "B refuses ✓"},
			},
		},
		"a state with a tau edge refuses nothing, and events of one shape are one": {
			Diagram: reading(refuser),
			Want: []cover.Key{
				{Criterion: "edge", Item: "A --> B : in?k (test.puml:L6)"},
				{Criterion: "edge", Item: "B --> C : tau (test.puml:L7)"},
				{Criterion: "edge", Item: "C --> A : out (test.puml:L8)"},
				{Criterion: "edge", Item: "C --> C : in?j (test.puml:L9)"},
				{Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Criterion: "refusal", Item: "A refuses out"},
				{Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "C refuses ✓"},
			},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := tc.Diagram(t)

			// Execute
			got := ircover.New(d).Universe()

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// reading is the diagram src as read.
func reading(src string) func(t *testing.T) *core.Diagram {
	return func(t *testing.T) *core.Diagram { return step2test.MustRead(t, "test.puml", src) }
}

// lineless is a diagram no reader read, as a composition may make one: its
// edges record no line, and two of them are alike but for their guards.
func lineless(t *testing.T) *core.Diagram {
	t.Helper()
	d := step2test.MustRead(t, "test.puml", "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p ; g1\nA --> B : p ; g2\n' CSDF-POST-MODE predicate\n@enduml\n")
	d.InitDrawn = nil
	for i := range d.Edges {
		d.Edges[i].Drawn = nil
	}
	return d
}

func linelessEnds(t *testing.T) *core.Diagram {
	t.Helper()
	d := step2test.MustRead(t, "test.puml", twoEnds)
	for i := range d.Ends {
		d.Ends[i].Drawn = nil
	}
	return d
}

func TestUniverseNamesARefusedEventAsCoreDiagramEventsDoes(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> A\nC --> C : in?j\nA --> B : in?k\nB --> A : zz\nB --> B : aa\nnote as channels\n  channel in : Nat\nend note\n' CSDF-POST-MODE predicate\n@enduml\n")

	// Execute
	var got []string
	for _, k := range ircover.New(d).Universe() {
		if k.Criterion == ircover.CriterionRefusal {
			got = append(got, k.Item)
		}
	}

	// Assert
	want := []string{"A refuses aa", "A refuses zz", "A refuses ✓", "B refuses in?k", "B refuses ✓", "C refuses aa", "C refuses zz", "C refuses ✓"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestRows(t *testing.T) {
	testCases := map[string]struct {
		Diagram     func(t *testing.T) *core.Diagram
		Trace       []string
		Refusals    []tracechk.Refusal
		WantRows    []cover.Row
		WantPartial []cover.Key
		WantOK      bool
	}{
		"an edge only some runs take is partial": {
			Diagram:     reading(forked),
			Trace:       []string{"p"},
			WantRows:    []cover.Row{{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"}},
			WantPartial: []cover.Key{{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"}, {Criterion: "edge", Item: "A --> C : p (test.puml:L7)"}},
			WantOK:      true,
		},
		"an edge every run takes is a row": {
			Diagram: reading(forked),
			Trace:   []string{"p", "p"},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> C : p (test.puml:L7)"},
				{Candidate: "t", Criterion: "edge", Item: "C --> A : tau (test.puml:L8)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
			},
			WantPartial: []cover.Key{{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"}},
			WantOK:      true,
		},
		"edges with no line are told apart": {
			Diagram:     lineless,
			Trace:       []string{"p"},
			WantRows:    []cover.Row{{Candidate: "t", Criterion: "start-end", Item: "[*] --> A"}},
			WantPartial: []cover.Key{{Criterion: "edge", Item: "A --> B : p (#0)"}, {Criterion: "edge", Item: "A --> B : p (#1)"}},
			WantOK:      true,
		},
		"a trace with no run covers nothing": {
			Diagram: reading(forked),
			Trace:   []string{"q"},
		},
		"a run ending in ✓ covers the end edge it takes": {
			Diagram: reading(ended),
			Trace:   []string{"r", "✓"},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> C : r (test.puml:L8)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Candidate: "t", Criterion: "start-end", Item: "C --> [*] (test.puml:L9)"},
			},
			WantOK: true,
		},
		"a run stopping in a state with an end edge, before ✓, does not cover it": {
			Diagram: reading(ended),
			Trace:   []string{"r"},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> C : r (test.puml:L8)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
			},
			WantOK: true,
		},
		"two end edges of one state are each taken by some run ending in ✓": {
			Diagram: reading(twoEnds),
			Trace:   []string{"r", "✓"},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> C : r (test.puml:L5)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L4)"},
			},
			WantPartial: []cover.Key{{Criterion: "start-end", Item: "C --> [*] (test.puml:L6)"}, {Criterion: "start-end", Item: "C --> [*] (test.puml:L7)"}},
			WantOK:      true,
		},
		"a run ending elsewhere covers the start only": {
			Diagram: reading(ended),
			Trace:   []string{"p", "q"},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> B : p (test.puml:L6)"},
				{Candidate: "t", Criterion: "edge", Item: "B --> A : q (test.puml:L7)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
			},
			WantOK: true,
		},
		"a refusal at the start by the only stable state covers its item": {
			Diagram:  reading(ended),
			Refusals: []tracechk.Refusal{{After: 0, Events: []string{"q"}}},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Candidate: "t", Criterion: "refusal", Item: "A refuses q"},
			},
			WantOK: true,
		},
		"a refusal of ✓ covers the item of the stable state with no end edge": {
			Diagram:  reading(ended),
			Refusals: []tracechk.Refusal{{After: 0, Events: []string{"✓"}}},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Candidate: "t", Criterion: "refusal", Item: "A refuses ✓"},
			},
			WantOK: true,
		},
		"a refusal after an event covers the item of the state every run is in": {
			Diagram:  reading(ended),
			Trace:    []string{"p"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"p"}}},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> B : p (test.puml:L6)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Candidate: "t", Criterion: "refusal", Item: "B refuses p"},
			},
			WantOK: true,
		},
		"a refusal by a state some runs end in only is partial": {
			Diagram:     reading(forked),
			Trace:       []string{"p"},
			Refusals:    []tracechk.Refusal{{After: 1, Events: []string{"p"}}},
			WantRows:    []cover.Row{{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"}},
			WantPartial: []cover.Key{{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"}, {Criterion: "edge", Item: "A --> C : p (test.puml:L7)"}, {Criterion: "refusal", Item: "B refuses p"}},
			WantOK:      true,
		},
		"a refusal is reached by tau steps and named by the label of the diagram": {
			Diagram:  reading(refuser),
			Trace:    []string{"in?3", "out"},
			Refusals: []tracechk.Refusal{{After: 2, Events: []string{"out"}}},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> B : in?k (test.puml:L6)"},
				{Candidate: "t", Criterion: "edge", Item: "B --> C : tau (test.puml:L7)"},
				{Candidate: "t", Criterion: "edge", Item: "C --> A : out (test.puml:L8)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Candidate: "t", Criterion: "refusal", Item: "A refuses out"},
			},
			WantOK: true,
		},
		"a refusal every run makes is no longer partial for another only some make": {
			Diagram:  reading("@startuml\nstate \"A\" as A\nstate \"S\" as S\nstate \"T\" as T\n[*] --> A\nA --> S : p\nA --> T : p\nT --> S : q\n' CSDF-POST-MODE predicate\n@enduml\n"),
			Trace:    []string{"p", "q"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"p"}}, {After: 2, Events: []string{"p"}}},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> T : p (test.puml:L7)"},
				{Candidate: "t", Criterion: "edge", Item: "T --> S : q (test.puml:L8)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
				{Candidate: "t", Criterion: "refusal", Item: "S refuses p"},
			},
			WantPartial: []cover.Key{{Criterion: "refusal", Item: "T refuses p"}},
			WantOK:      true,
		},
		"a refusal after a prefix into divergence, with no stable state, covers nothing": {
			Diagram:  reading("@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p\nB --> B : tau\n' CSDF-POST-MODE predicate\n@enduml\n"),
			Trace:    []string{"p"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"p"}}},
			WantRows: []cover.Row{
				{Candidate: "t", Criterion: "edge", Item: "A --> B : p (test.puml:L5)"},
				{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L4)"},
			},
			WantOK: true,
		},
		"a refusal of events together covers only states refusing every one": {
			Diagram:  reading(ended),
			Refusals: []tracechk.Refusal{{After: 0, Events: []string{"p", "q"}}},
			WantRows: []cover.Row{{Candidate: "t", Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"}},
			WantOK:   true,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			items := ircover.New(tc.Diagram(t))

			// Execute
			rows, partial, ok, err := items.Rows(tracechk.Trace{Name: "t", Events: tc.Trace, Refusals: tc.Refusals})
			if err != nil {
				t.Fatal(err)
			}

			// Assert
			if ok != tc.WantOK {
				t.Errorf("ok: want %v, got %v", tc.WantOK, ok)
			}
			if diff := cmp.Diff(tc.WantRows, rows); diff != "" {
				t.Errorf("rows: %s", diff)
			}
			if diff := cmp.Diff(tc.WantPartial, partial); diff != "" {
				t.Errorf("partial: %s", diff)
			}
		})
	}
}

func TestIdenticalEdgesAreOneItem(t *testing.T) {
	const twice = "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p ; g\nB --> A : q\nA --> B : p ; g\n' CSDF-POST-MODE predicate\n@enduml\n"
	testCases := map[string]struct {
		Diagram      func(t *testing.T) *core.Diagram
		WantEdges    []cover.Key
		WantSame     [][]string
		WantCoverage []cover.Row
	}{
		"edges alike but for their lines": {
			Diagram: func(t *testing.T) *core.Diagram { return step2test.MustRead(t, "test.puml", twice) },
			WantEdges: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (test.puml:L5)"},
				{Criterion: "edge", Item: "B --> A : q (test.puml:L6)"},
			},
			WantSame:     [][]string{{"A --> B : p (test.puml:L5)", "A --> B : p (test.puml:L7)"}},
			WantCoverage: []cover.Row{{Candidate: "t", Criterion: "edge", Item: "A --> B : p (test.puml:L5)"}},
		},
		"edges recording no line, alike but for their positions": {
			Diagram: func(t *testing.T) *core.Diagram {
				d := step2test.MustRead(t, "test.puml", twice)
				for i := range d.Edges {
					d.Edges[i].Drawn = nil
				}
				return d
			},
			WantEdges: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (#0)"},
				{Criterion: "edge", Item: "B --> A : q (#1)"},
			},
			WantSame:     [][]string{{"A --> B : p (#0)", "A --> B : p (#2)"}},
			WantCoverage: []cover.Row{{Candidate: "t", Criterion: "edge", Item: "A --> B : p (#0)"}},
		},
		"edges alike but for the hint of a hole of a guard": {
			Diagram: func(t *testing.T) *core.Diagram {
				d := step2test.MustRead(t, "test.puml", "@startuml\nstate \"A\" as A\nA : n ; N\nstate \"B\" as B\n[*] --> A\nA --> B : p ; $n > 0\nB --> A : q\nA --> B : p ; $n > 0\n' CSDF-POST-MODE predicate\n@enduml\n")
				a := d.Edges[2].Guard.Conjuncts[0].(clause.Atom)
				h := a.Parts[0].(clause.Hole)
				parts := append([]clause.Part{clause.Hole{Term: h.Term, Hint: "x"}}, a.Parts[1:]...)
				d.Edges[2].Guard = clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: parts}}}
				return d
			},
			WantEdges: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"},
				{Criterion: "edge", Item: "B --> A : q (test.puml:L7)"},
			},
			WantSame:     [][]string{{"A --> B : p (test.puml:L6)", "A --> B : p (test.puml:L8)"}},
			WantCoverage: []cover.Row{{Candidate: "t", Criterion: "edge", Item: "A --> B : p (test.puml:L6)"}},
		},
		"edges differing in their guards stay apart": {
			Diagram: lineless,
			WantEdges: []cover.Key{
				{Criterion: "edge", Item: "A --> B : p (#0)"},
				{Criterion: "edge", Item: "A --> B : p (#1)"},
			},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := tc.Diagram(t)

			// Execute
			items := ircover.New(d)
			rows, _, _, err := items.Rows(tracechk.Trace{Name: "t", Events: []string{"p"}})
			if err != nil {
				t.Fatal(err)
			}

			// Assert
			var edges []cover.Key
			for _, k := range items.Universe() {
				if k.Criterion == "edge" {
					edges = append(edges, k)
				}
			}
			if diff := cmp.Diff(tc.WantEdges, edges); diff != "" {
				t.Errorf("edges: %s", diff)
			}
			if diff := cmp.Diff(tc.WantSame, items.Same()); diff != "" {
				t.Errorf("same: %s", diff)
			}
			var edgeRows []cover.Row
			for _, r := range rows {
				if r.Criterion == "edge" {
					edgeRows = append(edgeRows, r)
				}
			}
			if diff := cmp.Diff(tc.WantCoverage, edgeRows); diff != "" {
				t.Errorf("rows: %s", diff)
			}
		})
	}
}

func TestUnmadeRefusals(t *testing.T) {
	testCases := map[string]struct {
		Diagram    string
		Trace      tracechk.Trace
		WantUnmade []tracechk.Refusal
	}{
		"a refusal some stable state makes is made": {
			Diagram: forked,
			Trace:   tracechk.Trace{Events: []string{"p"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"p"}}}},
		},
		"a refusal after a prefix into divergence is unmade": {
			Diagram:    "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p\nB --> B : tau\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:      tracechk.Trace{Events: []string{"p"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"p"}}}},
			WantUnmade: []tracechk.Refusal{{After: 1, Events: []string{"p"}}},
		},
		"a refusal no stable state makes is unmade": {
			Diagram:    ended,
			Trace:      tracechk.Trace{Refusals: []tracechk.Refusal{{After: 0, Events: []string{"p"}}}},
			WantUnmade: []tracechk.Refusal{{After: 0, Events: []string{"p"}}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			items := ircover.New(step2test.MustRead(t, "test.puml", tc.Diagram))

			// Execute
			got, err := items.UnmadeRefusals(tc.Trace)
			if err != nil {
				t.Fatal(err)
			}

			// Assert
			if diff := cmp.Diff(tc.WantUnmade, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestUnmadeRefusalsRefuseAPrefixTheDiagramCannotPerform(t *testing.T) {
	// Setup
	items := ircover.New(step2test.MustRead(t, "test.puml", forked))
	trace := tracechk.Trace{Events: []string{"q"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"p"}}}}

	// Execute
	_, err := items.UnmadeRefusals(trace)

	// Assert
	if err == nil {
		t.Fatal("want an error for a prefix the diagram cannot perform, not a refusal it does not make")
	}
}

func TestEdgesIdenticalButForWhereTheyWereDrawnAreOneItem(t *testing.T) {
	// Setup: three edges alike but for where they were drawn.
	d := step2test.MustRead(t, "test.puml", "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p\nA --> B : p\nA --> B : p\n' CSDF-POST-MODE predicate\n@enduml\n")
	d.InitDrawn = nil
	for i := range d.Edges {
		d.Edges[i].Drawn = []core.Position{{File: "a.puml", Line: 5 + i}}
	}

	// Execute
	items := ircover.New(d)

	// Assert: one item, and the warning names every index of the group.
	if got := items.Universe()[:2]; got[0].Item != "A --> B : p (a.puml:L5)" || got[1].Criterion == "edge" {
		t.Errorf("want one edge item, got %v", items.Universe())
	}
	want := [][]string{{"A --> B : p (a.puml:L5)", "A --> B : p (a.puml:L6)", "A --> B : p (a.puml:L7)"}}
	if diff := cmp.Diff(want, items.Same()); diff != "" {
		t.Error(diff)
	}
}

func TestUncoveredAreTheItemsNoTraceCoversInTheOrderOfTheUniverse(t *testing.T) {
	testCases := map[string]struct {
		Traces [][]string
		Want   []cover.Key
	}{
		"no trace covers every item": {
			Want: []cover.Key{{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"}, {Criterion: "edge", Item: "B --> A : q (test.puml:L7)"},
				{Criterion: "edge", Item: "A --> C : r (test.puml:L8)"},
				{Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"}, {Criterion: "start-end", Item: "C --> [*] (test.puml:L9)"},
				{Criterion: "refusal", Item: "A refuses q"}, {Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "B refuses p"}, {Criterion: "refusal", Item: "B refuses r"},
				{Criterion: "refusal", Item: "B refuses ✓"}, {Criterion: "refusal", Item: "C refuses p"},
				{Criterion: "refusal", Item: "C refuses q"}, {Criterion: "refusal", Item: "C refuses r"}},
		},
		"traces covering some leave the rest": {
			Traces: [][]string{{"r", "✓"}, {"r", "✓"}},
			Want: []cover.Key{{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"}, {Criterion: "edge", Item: "B --> A : q (test.puml:L7)"},
				{Criterion: "refusal", Item: "A refuses q"}, {Criterion: "refusal", Item: "A refuses ✓"},
				{Criterion: "refusal", Item: "B refuses p"}, {Criterion: "refusal", Item: "B refuses r"},
				{Criterion: "refusal", Item: "B refuses ✓"}, {Criterion: "refusal", Item: "C refuses p"},
				{Criterion: "refusal", Item: "C refuses q"}, {Criterion: "refusal", Item: "C refuses r"}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			items := ircover.New(step2test.MustRead(t, "test.puml", ended))
			var traces []tracechk.Trace
			for _, events := range tc.Traces {
				traces = append(traces, tracechk.Trace{Name: "t", Events: events})
			}

			// Execute
			got, err := items.Uncovered(traces)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Errorf("uncovered (-want +got):\n%s", diff)
			}
		})
	}
}
