package cover

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCoverage(t *testing.T) {
	cases := map[string]struct {
		universe []Key
		rows     []Row
		chosen   []Choice
		want     []Ratio
	}{
		"the items covered are counted against the universe per criterion": {
			universe: []Key{{"edge", "e1"}, {"edge", "e2"}, {"guard", "g1"}},
			chosen:   []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}},
			want: []Ratio{
				{Criterion: "edge", Covered: 1, Total: 2},
				{Criterion: "guard", Covered: 0, Total: 1},
			},
		},
		"the items of the rows are in the universe": {
			rows:   []Row{{Candidate: "a", Criterion: "edge", Item: "e1"}, {Candidate: "b", Criterion: "edge", Item: "e2"}},
			chosen: []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}},
			want:   []Ratio{{Criterion: "edge", Covered: 1, Total: 2}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Coverage(c.universe, c.rows, c.chosen)

			// Assert
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
