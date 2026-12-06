package explore

import (
	"slices"
	"testing"
)

func TestReductionsAreThoseTheOptionsTakeByCsdfirbmcsNamesInItsOrder(t *testing.T) {
	tests := map[string]struct {
		opts Options
		want []string
	}{
		"none":      {opts: Options{}, want: nil},
		"the cone":  {opts: Options{Cone: true}, want: []string{"cone"}},
		"por":       {opts: Options{POR: true}, want: []string{"por"}},
		"symmetry":  {opts: Options{Symmetry: &Symmetry{}}, want: []string{"symmetry"}},
		"all three": {opts: Options{Symmetry: &Symmetry{}, POR: true, Cone: true}, want: []string{"cone", "por", "symmetry"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.opts.Reductions()

			// Assert
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
