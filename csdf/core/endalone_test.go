package core_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestEdgeOutOfFindsTheFirstEdgeOutOfAState(t *testing.T) {
	tests := map[string]struct {
		src    string
		srcs   []string
		want   int
		wantOK bool
	}{
		"another edge out":              {src: "a", srcs: []string{"b", "a", "a"}, want: 1, wantOK: true},
		"no other edge out":             {src: "c", srcs: []string{"b", "a"}, want: -1, wantOK: false},
		"no edge in the diagram at all": {src: "a", srcs: nil, want: -1, wantOK: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := core.EdgeOutOf(tt.src, tt.srcs)

			// Assert
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("EdgeOutOf = %d, %v, want %d, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestEndErrorsGiveTheReason(t *testing.T) {
	tests := map[string]struct {
		err  error
		want string
	}{
		"an end edge beside another edge": {
			err:  &core.EndBesideError{End: "the end edge from a", Edge: "a --> b : go"},
			want: "the end edge from a leaves a state with another edge out, a --> b : go: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)",
		},
		"an end edge with a guard": {
			err:  &core.EndGuardError{End: "the end edge from done", State: "done"},
			want: "the end edge from done has a guard, which an end edge does not have: guard the edges into done instead (docs/CLAUSE_DESIGN.md)",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.err.Error()

			// Assert
			if got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEndsAloneWritesAnEndEdgeBesideOtherEdgesAsATauEdgeIntoAStateThatOnlyTerminates(t *testing.T) {
	tests := map[string]struct {
		d    *core.Diagram
		done string
		want *core.Diagram
	}{
		"done not held: written, labelled": {
			done: "done",
			d: &core.Diagram{States: []string{"a", "b"}, Init: "a",
				Edges: []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}},
				Ends:  []core.End{{Src: "a"}, {Src: "b"}}},
			want: &core.Diagram{States: []string{"a", "b", "done"}, Init: "a", Labels: map[string]string{"done": "SKIP"},
				Edges: []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}, {Src: "a", Dst: "done", Event: core.Event{Channel: core.Tau}}},
				Ends:  []core.End{{Src: "b"}, {Src: "done"}}},
		},
		"done held, a state that only terminates: the tau edge into it": {
			done: "done",
			d: &core.Diagram{States: []string{"a", "done"}, Init: "a", Labels: map[string]string{"done": "SKIP"},
				Edges: []core.Edge{{Src: "a", Dst: "done", Event: core.Event{Channel: "go"}}},
				Ends:  []core.End{{Src: "a"}, {Src: "done"}}},
			want: &core.Diagram{States: []string{"a", "done"}, Init: "a", Labels: map[string]string{"done": "SKIP"},
				Edges: []core.Edge{{Src: "a", Dst: "done", Event: core.Event{Channel: "go"}}, {Src: "a", Dst: "done", Event: core.Event{Channel: core.Tau}}},
				Ends:  []core.End{{Src: "done"}}},
		},
		"the tau edge after the last edge out of its source": {
			done: "c",
			d: &core.Diagram{States: []string{"a", "b", "c"}, Init: "a",
				Edges: []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}, {Src: "a", Dst: "c", Event: core.Event{Channel: "run"}}, {Src: "b", Dst: "c", Event: core.Event{Channel: "on"}}},
				Ends:  []core.End{{Src: "a"}, {Src: "c"}}},
			want: &core.Diagram{States: []string{"a", "b", "c"}, Init: "a",
				Edges: []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}, {Src: "a", Dst: "c", Event: core.Event{Channel: "run"}}, {Src: "a", Dst: "c", Event: core.Event{Channel: core.Tau}}, {Src: "b", Dst: "c", Event: core.Event{Channel: "on"}}},
				Ends:  []core.End{{Src: "c"}}},
		},
		"no end edge beside other edges: d as it is": {
			done: "done",
			d: &core.Diagram{States: []string{"a", "b"}, Init: "a",
				Edges: []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}},
				Ends:  []core.End{{Src: "b"}}},
			want: &core.Diagram{States: []string{"a", "b"}, Init: "a",
				Edges: []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}},
				Ends:  []core.End{{Src: "b"}}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := core.EndsAlone(tt.d, tt.done, "SKIP")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got, cmpopts.EquateEmpty(), sameClause); diff != "" {
				t.Errorf("EndsAlone (-want +got):\n%s", diff)
			}
			if err := got.WellFormed(); err != nil {
				t.Errorf("WellFormed() = %v, want what EndsAlone builds well formed", err)
			}
		})
	}
}

func TestEndsAloneRefusesADoneHeldThatIsNotAStateThatOnlyTerminates(t *testing.T) {
	tests := map[string]struct {
		d    *core.Diagram
		want string
	}{
		"done with an edge out": {
			d: &core.Diagram{States: []string{"a", "done"}, Init: "a",
				Edges: []core.Edge{{Src: "a", Dst: "done", Event: core.Event{Channel: "go"}}, {Src: "done", Dst: "a", Event: core.Event{Channel: "back"}}},
				Ends:  []core.End{{Src: "a"}, {Src: "done"}}},
			want: "core.EndsAlone: the state done is not one that only terminates",
		},
		"done with no end edge": {
			d: &core.Diagram{States: []string{"a", "done"}, Init: "a",
				Edges: []core.Edge{{Src: "a", Dst: "done", Event: core.Event{Channel: "go"}}},
				Ends:  []core.End{{Src: "a"}}},
			want: "core.EndsAlone: the state done is not one that only terminates",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := core.EndsAlone(tt.d, "done", "SKIP")

			// Assert
			coretest.AssertErrorContains(t, err, tt.want)
		})
	}
}

func TestSourcesAreTheSourcesOfTheEdgesInTheirOrder(t *testing.T) {
	// Setup
	edges := []core.Edge{{Src: "b", Dst: "a"}, {Src: "a", Dst: "a"}, {Src: "b", Dst: "c"}}

	// Execute
	got := core.Sources(edges, core.Edge.Source)

	// Assert
	if diff := cmp.Diff([]string{"b", "a", "b"}, got); diff != "" {
		t.Errorf("Sources (-want +got):\n%s", diff)
	}
}

// TestNameIsAnEdgeAsADiagramWritesIt names an edge by its states and its
// event as a diagram writes them, with no clause.
func TestNameIsAnEdgeAsADiagramWritesIt(t *testing.T) {
	// Setup
	e := core.Edge{Src: "idle", Dst: "busy", Event: core.Event{Channel: "coin", Fields: []core.Field{{Name: "n"}}}}

	// Execute
	got := e.Name()

	// Assert
	if want := "idle --> busy : coin?n"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}

func TestOmegaIsNoStateADiagramCanName(t *testing.T) {
	// Execute
	got := ident.Is(core.Omega)

	// Assert
	if got {
		t.Errorf("Omega = %q is an identifier, which a state ID may be", core.Omega)
	}
}

func TestDescribedIsTheNameOfAnEdgeAndWhereItWasDrawn(t *testing.T) {
	// Setup
	e := core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Drawn: core.DrawnAt("d.puml", 3)}

	// Execute
	got := e.Described()

	// Verify
	if want := "a --> b : go" + core.DrawnNote(e.Drawn); got != want {
		t.Errorf("Described = %q, want %q", got, want)
	}
}
