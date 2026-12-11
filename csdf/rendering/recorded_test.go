package rendering_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

func TestMarkerShapedSaysWhetherAnAtomHoldsTheMarkerPrefix(t *testing.T) {
	tests := map[string]struct {
		source string
		want   bool
	}{
		"an atom holding the prefix":      {source: "csdfbuiltin.Eq($n', 0)", want: true},
		"a nested conjunction holding it": {source: "$m == 1 && ($n == 0 || csdfbuiltin.Eq($n', 0))", want: true},
		"a clause holding no marker":      {source: "$n' == 0", want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse(tt.source)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := rendering.MarkerShaped(f)

			// Assert
			if got != tt.want {
				t.Errorf("MarkerShaped(%q) = %v, want %v", tt.source, got, tt.want)
			}
		})
	}
}
