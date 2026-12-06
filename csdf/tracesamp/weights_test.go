package tracesamp_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/google/go-cmp/cmp"
)

func TestReadWeights(t *testing.T) {
	testCases := map[string]struct {
		Input string
		Want  map[string]float64
	}{
		"a line per channel, blank lines skipped": {
			Input: "insert\t2\n\nchoose\t0.5\n",
			Want:  map[string]float64{"insert": 2, "choose": 0.5},
		},
		"a quoted name": {
			Input: "\"insert\"\t0\n",
			Want:  map[string]float64{"insert": 0},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got, err := tracesamp.ReadWeights(strings.NewReader(tc.Input))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestReadWeightsRefusesALineThatIsNoChannelAndWeight(t *testing.T) {
	for _, input := range []string{"insert\n", "insert\t-1\n", "insert\tx\n", "insert\t1\t2\n"} {
		t.Run(input, func(t *testing.T) {
			if _, err := tracesamp.ReadWeights(strings.NewReader(input)); err == nil {
				t.Errorf("want an error for %q", input)
			}
		})
	}
}

func TestWeightByChannel(t *testing.T) {
	// Setup
	s := tracesamp.New(read(t, "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : z\na --> a : in?k\nnote as channels\n  channel in : K\nend note\n@enduml\n"))

	// Execute
	weight, err := s.WeightByChannel(map[string]float64{"in": 3})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got := []float64{weight("in?k"), weight("z")}; !cmp.Equal(got, []float64{3, 1}) {
		t.Errorf("want [3 1], got %v", got)
	}
}

func TestWeightByChannelRefusesAChannelNoEdgeIsOn(t *testing.T) {
	s := tracesamp.New(read(t, branching))
	if _, err := s.WeightByChannel(map[string]float64{"w": 3}); err == nil {
		t.Error("want an error")
	}
}
