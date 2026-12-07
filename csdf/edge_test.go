package csdf

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

// TestSourcesAreTheSourcesOfTheEdgesOfAPlainDiagramInTheirOrder reads the
// sources of a plain diagram's edges as core reads those of its own, for
// core.EdgeOutOf.
func TestSourcesAreTheSourcesOfTheEdgesOfAPlainDiagramInTheirOrder(t *testing.T) {
	// Setup
	edges := []Edge{{Src: "b", Dst: "a"}, {Src: "a", Dst: "a"}, {Src: "b", Dst: "c"}}

	// Execute
	got := core.Sources(edges, Edge.Source)

	// Assert
	if diff := cmp.Diff([]string{"b", "a", "b"}, got); diff != "" {
		t.Errorf("core.Sources (-want +got):\n%s", diff)
	}
}

// TestNameIsAnEdgeOfAPlainDiagramAsWritten names an edge as the diagram
// writes it, with no clause.
func TestNameIsAnEdgeOfAPlainDiagramAsWritten(t *testing.T) {
	// Setup
	e := Edge{Src: "idle", Dst: "busy", Event: "coin?n", Line: 5}

	// Execute
	got := e.Name()

	// Assert
	if want := "idle --> busy : coin?n"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}
