package cover

import (
	"reflect"
	"testing"
)

func TestCoverageShouldCountCoveredItemsAgainstTheUniversePerCriterion(t *testing.T) {
	universe := []Key{{"edge", "e1"}, {"edge", "e2"}, {"guard", "g1"}}
	chosen := []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}}

	got := Coverage(universe, chosen)

	want := []Ratio{
		{Criterion: "edge", Covered: 1, Total: 2},
		{Criterion: "guard", Covered: 0, Total: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCoverageShouldCountACoveredItemOutsideTheUniverseInIt(t *testing.T) {
	chosen := []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}}

	got := Coverage(nil, chosen)

	want := []Ratio{{Criterion: "edge", Covered: 1, Total: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
