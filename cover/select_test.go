package cover

import (
	"math"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSelect(t *testing.T) {
	five := 5.0
	cases := map[string]struct {
		rows    []Row
		weights Weights
		limit   int
		want    []Choice
	}{
		"the candidate covering the most weight is picked first": {
			rows: []Row{
				{Candidate: "a", Criterion: "edge", Item: "e1"},
				{Candidate: "b", Criterion: "edge", Item: "e1"},
				{Candidate: "b", Criterion: "edge", Item: "e2"},
			},
			limit: math.MaxInt,
			want:  []Choice{{Candidate: "b", Gain: 2, New: []Key{{"edge", "e1"}, {"edge", "e2"}}}},
		},
		"the choice stops at the limit": {
			rows: []Row{
				{Candidate: "a", Criterion: "edge", Item: "e1"},
				{Candidate: "b", Criterion: "edge", Item: "e2"},
			},
			limit: 1,
			want:  []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}},
		},
		"the choice stops when no candidate adds weight": {
			rows: []Row{
				{Candidate: "a", Criterion: "edge", Item: "e1"},
				{Candidate: "b", Criterion: "edge", Item: "e1"},
			},
			limit: math.MaxInt,
			want:  []Choice{{Candidate: "a", Gain: 1, New: []Key{{"edge", "e1"}}}},
		},
		"ties are broken by the candidate's name": {
			rows: []Row{
				{Candidate: "b", Criterion: "edge", Item: "e1"},
				{Candidate: "a", Criterion: "edge", Item: "e2"},
			},
			limit: math.MaxInt,
			want: []Choice{
				{Candidate: "a", Gain: 1, New: []Key{{"edge", "e2"}}},
				{Candidate: "b", Gain: 1, New: []Key{{"edge", "e1"}}},
			},
		},
		"items weigh their criterion's weight": {
			rows: []Row{
				{Candidate: "a", Criterion: "edge", Item: "e1"},
				{Candidate: "a", Criterion: "edge", Item: "e2"},
				{Candidate: "b", Criterion: "guard", Item: "g1"},
			},
			weights: Weights{"guard": 3},
			limit:   1,
			want:    []Choice{{Candidate: "b", Gain: 3, New: []Key{{"guard", "g1"}}}},
		},
		"the weight a row gives its item is preferred to its criterion's": {
			rows: []Row{
				{Candidate: "a", Criterion: "edge", Item: "e1"},
				{Candidate: "a", Criterion: "edge", Item: "e2"},
				{Candidate: "b", Criterion: "edge", Item: "e3", Weight: &five},
			},
			weights: Weights{"edge": 2},
			limit:   1,
			want:    []Choice{{Candidate: "b", Gain: 5, New: []Key{{"edge", "e3"}}}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Select(c.rows, c.weights, c.limit)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestSelectRefusal(t *testing.T) {
	one, two := 1.0, 2.0
	cases := map[string]struct {
		rows    []Row
		weights Weights
	}{
		"one item given two weights": {
			rows: []Row{
				{Candidate: "a", Criterion: "edge", Item: "e1", Weight: &one},
				{Candidate: "b", Criterion: "edge", Item: "e1", Weight: &two},
			},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Select(c.rows, c.weights, math.MaxInt)

			// Assert
			if err == nil {
				t.Error("got no error, want one")
			}
		})
	}
}

func TestUnusedCriteria(t *testing.T) {
	// Setup
	rows := []Row{{Candidate: "a", Criterion: "edge", Item: "e1"}}

	// Execute
	got := UnusedCriteria(Weights{"edge": 1, "guard": 2, "data": 3}, rows)

	// Assert
	if diff := cmp.Diff([]string{"data", "guard"}, got); diff != "" {
		t.Error(diff)
	}
}
