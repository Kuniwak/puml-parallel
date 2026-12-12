package guard_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
)

// forked is s0 -τ-> s1 -a-> s2 and s0 -a-> s3, ending at s3, with s1 -b->
// never taken; each edge's guard one leaf, true but b's.
func forked() *modeltest.Graph {
	return &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{{Src: "s0", Channel: "tau"}, {Src: "s1", Channel: "a"}, {Src: "s0", Channel: "a"}, {Src: "s1", Channel: "b"}},
		Pairs: map[string][]modeltest.Pair{
			"s0": {{Edge: 0, Next: "s1"}, {Edge: 2, Next: "s3"}},
			"s1": {{Edge: 1, Next: "s2"}},
			"s3": {modeltest.End},
		},
		Guards: func(_ context.Context, _ model.State, edge int, _ []*value.Value) ([]guardtree.Conjunct, error) {
			return []guardtree.Conjunct{guardtree.EvaluatedOf(new(edge != 3))}, nil
		},
	}
}

// leaves are the leaves of the edge, of one leaf true but of b.
func leaves(edge int) guard.Leaves {
	return guard.Leaves{Edge: edge, Received: []*value.Value{}, Values: []guardtree.Conjunct{guardtree.EvaluatedOf(new(edge != 3))}}
}

func TestReplayIsEveryRunPerformingTheTraceEachStepWithTheLeavesOfTheEdgesOutOfItsState(t *testing.T) {
	// Setup
	atS0, atS1 := []guard.Leaves{leaves(0), leaves(2)}, []guard.Leaves{leaves(1), leaves(3)}
	taken := func(edge int) *guard.Leaves { l := leaves(edge); return &l }
	tests := map[string]struct {
		events []string
		want   []guard.Run
	}{
		"τ before an event, two runs": {events: []string{"a"}, want: []guard.Run{
			{Steps: []guard.Step{{Out: atS0, Taken: taken(0)}, {Out: atS1, Taken: taken(1)}, {}}},
			{Steps: []guard.Step{{Out: atS0, Taken: taken(2)}, {}}},
		}},
		"τ after the last event, a run past the end": {events: []string{}, want: []guard.Run{
			{Steps: []guard.Step{{Out: atS0}}},
			{Steps: []guard.Step{{Out: atS0, Taken: taken(0)}, {Out: atS1}}, AfterEnd: true},
		}},
		"✓ ending a run": {events: []string{"a", "✓"}, want: []guard.Run{
			{Steps: []guard.Step{{Out: atS0, Taken: taken(2)}, {}}},
		}},
		"no run": {events: []string{"b"}, want: []guard.Run{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := guard.Replay(t.Context(), forked(), tc.events, 10)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got, cmp.Comparer(value.Equal)); diff != "" {
				t.Errorf("Replay (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReplayRefusesMoreRunsThanItsBound(t *testing.T) {
	// Execute
	_, err := guard.Replay(t.Context(), forked(), []string{"a"}, 1)

	// Verify
	if !errors.Is(err, guard.ErrTooManyRuns) {
		t.Errorf("err = %v, want ErrTooManyRuns", err)
	}
}

func TestReplayMatchesAnEventByTheValuesOfItsFields(t *testing.T) {
	// Setup
	g := &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{{Src: "s0", Channel: "put", Fields: []model.Field{{Name: "v", Send: true}}}},
		Pairs: map[string][]modeltest.Pair{
			"s0": {{Edge: 0, Values: []*value.Value{value.String("1")}, Next: "s1"}, {Edge: 0, Values: []*value.Value{value.Int(1)}, Next: "s2"}},
		},
		Guards: func(context.Context, model.State, int, []*value.Value) ([]guardtree.Conjunct, error) { return nil, nil },
	}
	tests := map[string]struct {
		event string
		want  int
	}{
		"the string":           {event: `put!"1"`, want: 1},
		"the integer":          {event: `put!1`, want: 1},
		"a name, of any value": {event: `put!v`, want: 2},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := guard.Replay(t.Context(), g, []string{tc.event}, 10)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tc.want {
				t.Errorf("Replay gives %d runs, want %d", len(got), tc.want)
			}
		})
	}
}

func TestReplayCountsTheRunsPastTheEndAgainstItsBound(t *testing.T) {
	// Execute
	_, err := guard.Replay(t.Context(), forked(), []string{}, 1)

	// Verify
	if !errors.Is(err, guard.ErrTooManyRuns) {
		t.Errorf("err = %v, want ErrTooManyRuns", err)
	}
}
