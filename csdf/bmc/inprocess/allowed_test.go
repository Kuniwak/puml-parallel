package inprocess

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func TestAllowedListsTheValuesAPostAtomAllowsInTheOrderOfItsPrimedArguments(t *testing.T) {
	one, two, three := value.Int(1), value.Int(2), value.Int(3)
	tests := map[string]struct {
		v      *value.Value
		in     bool
		places []int
		want   [][]*value.Value
	}{
		"Eq($x', e)":           {v: one, want: [][]*value.Value{{one}}},
		"In($x', e)":           {v: spec.Tup(two, one), in: true, want: [][]*value.Value{{two}, {one}}},
		"Eq(Tup($y', $x'), e)": {v: spec.Tup(one, two), places: []int{1, 0}, want: [][]*value.Value{{two, one}}},
		"In(Tup($x', $y'), e)": {v: spec.SetOf(spec.Tup(one, two), spec.Tup(three, one)), in: true, places: []int{0, 1}, want: [][]*value.Value{{one, two}, {three, one}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := Allowed(tc.v, tc.in, tc.places)
			if d := cmp.Diff(tc.want, got, cmp.Comparer(value.Equal)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestAllowedRaisesOfATupleOfAnotherLength(t *testing.T) {
	var err error
	func() {
		defer spec.Catch(&err)
		Allowed(spec.Tup(value.Int(1)), false, []int{0, 1})
	}()
	if !spec.IsKind(err, spec.ValueError) {
		t.Errorf("err = %v, want a ValueError", err)
	}
}
