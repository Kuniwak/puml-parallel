package cover

import (
	"reflect"
	"testing"
)

func TestCoverageShouldCountCoveredItemsAgainstTheUniversePerCriterion(t *testing.T) {
	universe := []Key{{"edge", "e1"}, {"edge", "e2"}, {"guard", "g1"}}
	chosen := []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}}

	got := Coverage(universe, nil, chosen)

	want := []Ratio{
		{Criterion: "edge", Covered: 1, Total: 2},
		{Criterion: "guard", Covered: 0, Total: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCoverageShouldCountTheItemsOfTheRowsInTheUniverse(t *testing.T) {
	rows := []Row{{Candidate: "a", Criterion: "edge", Item: "e1"}, {Candidate: "b", Criterion: "edge", Item: "e2"}}
	chosen := []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}}

	got := Coverage(nil, rows, chosen)

	want := []Ratio{{Criterion: "edge", Covered: 1, Total: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
