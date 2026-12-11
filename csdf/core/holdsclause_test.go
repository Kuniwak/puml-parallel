package core_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestHoldsAClause(t *testing.T) {
	t.Parallel()
	atom := clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text("ok")}}}}
	tests := map[string]struct {
		diagram core.Diagram
		want    bool
	}{
		"events alone":     {diagram: core.Diagram{Edges: []core.Edge{{Src: "s0", Dst: "s0"}}}, want: false},
		"an initial post":  {diagram: core.Diagram{InitPost: atom}, want: true},
		"a guard of edge":  {diagram: core.Diagram{Edges: []core.Edge{{Src: "s0", Dst: "s0", Guard: atom}}}, want: true},
		"a post of edge":   {diagram: core.Diagram{Edges: []core.Edge{{Src: "s0", Dst: "s0", Post: atom}}}, want: true},
		"no edge, no post": {diagram: core.Diagram{}, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Execute
			got := tt.diagram.HoldsAClause()

			// Verify
			if got != tt.want {
				t.Errorf("want %v, got %v", tt.want, got)
			}
		})
	}
}
