package cover

import (
	"math"
	"reflect"
	"testing"
)

func TestSelectShouldPickTheCandidateCoveringTheMostWeightFirst(t *testing.T) {
	rows := []Row{
		{Candidate: "a", Criterion: "edge", Item: "e1"},
		{Candidate: "b", Criterion: "edge", Item: "e1"},
		{Candidate: "b", Criterion: "edge", Item: "e2"},
	}

	got, err := Select(rows, Weights{}, math.MaxInt)
	if err != nil {
		t.Fatal(err)
	}

	want := []Choice{
		{Candidate: "b", Gain: 2, New: []Key{{"edge", "e1"}, {"edge", "e2"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSelectShouldStopAtTheBudget(t *testing.T) {
	rows := []Row{
		{Candidate: "a", Criterion: "edge", Item: "e1"},
		{Candidate: "b", Criterion: "edge", Item: "e2"},
	}

	got, err := Select(rows, Weights{}, 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Errorf("got %d choices, want 1: %+v", len(got), got)
	}
}

func TestSelectShouldStopWhenNoCandidateAddsWeight(t *testing.T) {
	rows := []Row{
		{Candidate: "a", Criterion: "edge", Item: "e1"},
		{Candidate: "b", Criterion: "edge", Item: "e1"},
	}

	got, err := Select(rows, Weights{}, math.MaxInt)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Errorf("got %d choices, want 1: %+v", len(got), got)
	}
}

func TestSelectShouldBreakTiesByTheCandidateName(t *testing.T) {
	rows := []Row{
		{Candidate: "b", Criterion: "edge", Item: "e1"},
		{Candidate: "a", Criterion: "edge", Item: "e2"},
	}

	got, err := Select(rows, Weights{}, math.MaxInt)
	if err != nil {
		t.Fatal(err)
	}

	if got[0].Candidate != "a" || got[1].Candidate != "b" {
		t.Errorf("got %+v, want a then b", got)
	}
}

func TestSelectShouldWeighItemsByTheirCriterion(t *testing.T) {
	rows := []Row{
		{Candidate: "a", Criterion: "edge", Item: "e1"},
		{Candidate: "a", Criterion: "edge", Item: "e2"},
		{Candidate: "b", Criterion: "guard", Item: "g1"},
	}

	got, err := Select(rows, Weights{"guard": 3}, 1)
	if err != nil {
		t.Fatal(err)
	}

	if got[0].Candidate != "b" || got[0].Gain != 3 {
		t.Errorf("got %+v, want b with gain 3", got)
	}
}

func TestSelectShouldPreferTheWeightARowGivesItsItem(t *testing.T) {
	w := 5.0
	rows := []Row{
		{Candidate: "a", Criterion: "edge", Item: "e1"},
		{Candidate: "a", Criterion: "edge", Item: "e2"},
		{Candidate: "b", Criterion: "edge", Item: "e3", Weight: &w},
	}

	got, err := Select(rows, Weights{"edge": 2}, 1)
	if err != nil {
		t.Fatal(err)
	}

	if got[0].Candidate != "b" || got[0].Gain != 5 {
		t.Errorf("got %+v, want b with gain 5", got)
	}
}

func TestSelectShouldRefuseOneItemGivenTwoWeights(t *testing.T) {
	w1, w2 := 1.0, 2.0
	rows := []Row{
		{Candidate: "a", Criterion: "edge", Item: "e1", Weight: &w1},
		{Candidate: "b", Criterion: "edge", Item: "e1", Weight: &w2},
	}

	if _, err := Select(rows, Weights{}, math.MaxInt); err == nil {
		t.Error("got no error, want one")
	}
}
