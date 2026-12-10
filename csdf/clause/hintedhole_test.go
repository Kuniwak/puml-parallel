package clause_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

func TestHintedHoleSaysWhetherAPartIsAHoleWhoseTermAHintNames(t *testing.T) {
	tests := map[string]struct {
		part clause.Part
		want bool
	}{
		"a hinted hole":   {clause.Hole{Term: clause.Free{Name: "n"}, Hint: "k"}, true},
		"a hole unhinted": {clause.Hole{Term: clause.Free{Name: "n"}}, false},
		"a text":          {clause.Text("x"), false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, got := clause.HintedHole(tt.part)

			// Assert
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
