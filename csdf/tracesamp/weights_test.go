package tracesamp_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestReadWeights(t *testing.T) {
	testCases := map[string]struct {
		Input   string
		Want    map[string]float64
		WantErr bool
	}{
		"a line per channel, blank lines skipped": {
			Input: "insert\t2\n\nchoose\t0.5\n",
			Want:  map[string]float64{"insert": 2, "choose": 0.5},
		},
		"a quoted name": {
			Input: "\"insert\"\t0\n",
			Want:  map[string]float64{"insert": 0},
		},
		"a line of no weight":        {Input: "insert\n", WantErr: true},
		"a negative weight":          {Input: "insert\t-1\n", WantErr: true},
		"a weight that is no number": {Input: "insert\tx\n", WantErr: true},
		"a line of three columns":    {Input: "insert\t1\t2\n", WantErr: true},
		"a weight that is NaN":       {Input: "insert\tNaN\n", WantErr: true},
		"a weight that is infinite":  {Input: "insert\t+Inf\n", WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tracesamp.ReadWeights(strings.NewReader(tc.Input))

			// Assert
			if tc.WantErr {
				if err == nil {
					t.Errorf("want an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestWeightByChannel(t *testing.T) {
	diagram := "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : z\na --> a : in?k\nnote as channels\n  channel in : K\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"

	testCases := map[string]struct {
		Weights map[string]float64
		Want    []float64 // the weights of in?k and z
		WantErr bool
	}{
		"a channel as given, the others 1":   {Weights: map[string]float64{"in": 3}, Want: []float64{3, 1}},
		"a channel no edge is on is refused": {Weights: map[string]float64{"w": 3}, WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(diagram)))

			// Execute
			weight, err := s.WeightByChannel(tc.Weights)

			// Assert
			if tc.WantErr {
				if err == nil {
					t.Error("want an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, []float64{weight("in?k"), weight("z")}); diff != "" {
				t.Error(diff)
			}
		})
	}
}
