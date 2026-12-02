package rendering

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestUnwiredDropsOnlyTheSpaceThatEndedAHole(t *testing.T) {
	tests := map[string]struct{ pieces, want []string }{
		"before a character that could continue a name (representative value)": {
			pieces: []string{"", " は ", ""}, want: []string{"", "は ", ""},
		},
		"before a character that could not (representative value)": {
			pieces: []string{"", " + 1"}, want: []string{"", " + 1"},
		},
		"the text before the first hole keeps its space (boundary value)": {
			pieces: []string{" a", " b"}, want: []string{" a", "b"},
		},
		"a piece that is only a space (boundary value)": {
			pieces: []string{"", " ", ""}, want: []string{"", " ", ""},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := unwired(tt.pieces)

			// Assert
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
