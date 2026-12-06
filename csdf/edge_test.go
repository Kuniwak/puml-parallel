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
