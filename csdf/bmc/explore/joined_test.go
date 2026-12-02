package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestJoinedGivesTheEntriesAgreeingOnTheDepthsBothGiveByKind(t *testing.T) {
	i := value.Int
	vs := func(rows ...[]*value.Value) [][]*value.Value { return rows }
	row := func(xs ...*value.Value) []*value.Value { return xs }
	tests := map[string]struct {
		given []givenValuations
		want  []map[int]*value.Value
	}{
		"none":             {nil, []map[int]*value.Value{{}}},
		"one":              {[]givenValuations{{[]int{0}, vs(row(i(1)), row(i(2)))}}, []map[int]*value.Value{{0: i(1)}, {0: i(2)}}},
		"apart, a product": {[]givenValuations{{[]int{0}, vs(row(i(1)), row(i(2)))}, {[]int{1}, vs(row(i(5)))}}, []map[int]*value.Value{{0: i(1), 1: i(5)}, {0: i(2), 1: i(5)}}},
		"on a shared depth": {[]givenValuations{{[]int{0}, vs(row(i(1)), row(i(2)))}, {[]int{1, 0}, vs(row(i(5), i(2)), row(i(6), i(3)))}},
			[]map[int]*value.Value{{0: i(2), 1: i(5)}}},
		"1 and True apart": {[]givenValuations{{[]int{0}, vs(row(i(1)))}, {[]int{0}, vs(row(value.Bool(true)))}}, nil},
		"a duplicate once": {[]givenValuations{{[]int{0}, vs(row(i(1)), row(i(1)))}}, []map[int]*value.Value{{0: i(1)}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := joined(tc.given)

			// Assert
			if d := cmp.Diff(tc.want, got, cmp.Comparer(value.Equal), cmpopts.EquateEmpty()); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
