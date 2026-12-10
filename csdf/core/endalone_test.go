package core

import (
	"testing"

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
			got, ok := EdgeOutOf(tt.src, tt.srcs)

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
			err:  &EndBesideError{End: "the end edge from a", Edge: "a --> b : go"},
			want: "the end edge from a leaves a state with another edge out, a --> b : go: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)",
		},
		"an end edge with a guard": {
			err:  &EndGuardError{End: "the end edge from done", State: "done"},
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
		d    *Diagram
		done string
		want *Diagram
	}{
		"done not held: written, labelled": {
			done: "done",
			d: &Diagram{States: []string{"a", "b"}, Init: "a",
				Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}}},
				Ends:  []End{{Src: "a"}, {Src: "b"}}},
			want: &Diagram{States: []string{"a", "b", "done"}, Init: "a", Labels: map[string]string{"done": "SKIP"},
				Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}}, {Src: "a", Dst: "done", Event: Event{Channel: Tau}}},
				Ends:  []End{{Src: "b"}, {Src: "done"}}},
		},
		"done held, a state that only terminates: the tau edge into it": {
			done: "done",
			d: &Diagram{States: []string{"a", "done"}, Init: "a", Labels: map[string]string{"done": "SKIP"},
				Edges: []Edge{{Src: "a", Dst: "done", Event: Event{Channel: "go"}}},
				Ends:  []End{{Src: "a"}, {Src: "done"}}},
			want: &Diagram{States: []string{"a", "done"}, Init: "a", Labels: map[string]string{"done": "SKIP"},
				Edges: []Edge{{Src: "a", Dst: "done", Event: Event{Channel: "go"}}, {Src: "a", Dst: "done", Event: Event{Channel: Tau}}},
				Ends:  []End{{Src: "done"}}},
		},
		"the tau edge after the last edge out of its source": {
			done: "c",
			d: &Diagram{States: []string{"a", "b", "c"}, Init: "a",
				Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}}, {Src: "a", Dst: "c", Event: Event{Channel: "run"}}, {Src: "b", Dst: "c", Event: Event{Channel: "on"}}},
				Ends:  []End{{Src: "a"}, {Src: "c"}}},
			want: &Diagram{States: []string{"a", "b", "c"}, Init: "a",
				Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}}, {Src: "a", Dst: "c", Event: Event{Channel: "run"}}, {Src: "a", Dst: "c", Event: Event{Channel: Tau}}, {Src: "b", Dst: "c", Event: Event{Channel: "on"}}},
				Ends:  []End{{Src: "c"}}},
		},
		"no end edge beside other edges: d as it is": {
			done: "done",
			d: &Diagram{States: []string{"a", "b"}, Init: "a",
				Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}}},
				Ends:  []End{{Src: "b"}}},
			want: &Diagram{States: []string{"a", "b"}, Init: "a",
				Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}}},
				Ends:  []End{{Src: "b"}}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := EndsAlone(tt.d, tt.done, "SKIP")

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
		d    *Diagram
		want string
	}{
		"done with an edge out": {
			d: &Diagram{States: []string{"a", "done"}, Init: "a",
				Edges: []Edge{{Src: "a", Dst: "done", Event: Event{Channel: "go"}}, {Src: "done", Dst: "a", Event: Event{Channel: "back"}}},
				Ends:  []End{{Src: "a"}, {Src: "done"}}},
			want: "core.EndsAlone: the state done is not one that only terminates",
		},
		"done with no end edge": {
			d: &Diagram{States: []string{"a", "done"}, Init: "a",
				Edges: []Edge{{Src: "a", Dst: "done", Event: Event{Channel: "go"}}},
				Ends:  []End{{Src: "a"}}},
			want: "core.EndsAlone: the state done is not one that only terminates",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := EndsAlone(tt.d, "done", "SKIP")

			// Assert
			assertErrorContains(t, err, tt.want)
		})
	}
}

func TestSourcesAreTheSourcesOfTheEdgesInTheirOrder(t *testing.T) {
	// Setup
	edges := []Edge{{Src: "b", Dst: "a"}, {Src: "a", Dst: "a"}, {Src: "b", Dst: "c"}}

	// Execute
	got := Sources(edges, Edge.Source)

	// Assert
	if diff := cmp.Diff([]string{"b", "a", "b"}, got); diff != "" {
		t.Errorf("Sources (-want +got):\n%s", diff)
	}
}

// TestNameIsAnEdgeAsADiagramWritesIt names an edge by its states and its
// event as a diagram writes them, with no clause.
func TestNameIsAnEdgeAsADiagramWritesIt(t *testing.T) {
	// Setup
	e := Edge{Src: "idle", Dst: "busy", Event: Event{Channel: "coin", Fields: []Field{{Name: "n"}}}}

	// Execute
	got := e.Name()

	// Assert
	if want := "idle --> busy : coin?n"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}

func TestOmegaIsNoStateADiagramCanName(t *testing.T) {
	// Execute
	got := ident.Is(Omega)

	// Assert
	if got {
		t.Errorf("Omega = %q is an identifier, which a state ID may be", Omega)
	}
}

func TestDescribedIsTheNameOfAnEdgeAndWhereItWasDrawn(t *testing.T) {
	// Setup
	e := Edge{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Drawn: DrawnAt("d.puml", 3)}

	// Execute
	got := e.Described()

	// Verify
	if want := "a --> b : go" + DrawnNote(e.Drawn); got != want {
		t.Errorf("Described = %q, want %q", got, want)
	}
}
