package explore

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func TestProductGivesEveryChoiceTheFirstLevelOutermost(t *testing.T) {
	testCases := map[string]struct {
		Levels [][]*value.Value
		Want   []string
	}{
		"two levels":      {Levels: [][]*value.Value{{value.Int(0), value.Int(1)}, {value.Int(2), value.Int(3)}}, Want: []string{"0 2", "0 3", "1 2", "1 3"}},
		"no level":        {Levels: nil, Want: []string{""}},
		"a level of none": {Levels: [][]*value.Value{{value.Int(0)}, {}}, Want: nil},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			var got []string
			for choice := range product(tc.Levels) {
				parts := make([]string, len(choice))
				for i, v := range choice {
					parts[i] = v.String()
				}
				got = append(got, strings.Join(parts, " "))
			}

			// Assert
			if d := cmp.Diff(tc.Want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
