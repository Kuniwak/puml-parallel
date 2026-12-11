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

// put is s0 -put?x!y-> s1, s0 -go-> s1 and s1 -back-> s0, its guards of a
// leaf true when the edge is go or the value x receives is 1, then a leaf
// not evaluated.
func put() *inputs {
	return &inputs{Graph: &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{
			{Src: "s0", Channel: "put", Fields: []model.Field{{Name: "x"}, {Name: "y", Send: true}}},
			{Src: "s0", Channel: "go"},
			{Src: "s1", Channel: "back"},
		},
		Pairs: map[string][]modeltest.Pair{"s0": {{Edge: 1, Next: "s1"}}, "s1": {{Edge: 2, Next: "s0"}}},
		Guards: func(_ context.Context, _ model.State, edge int, received []*value.Value) ([]guardtree.Conjunct, error) {
			return []guardtree.Conjunct{guardtree.EvaluatedOf(new(edge == 1 || len(received) > 0 && value.Equal(received[0], value.Int(1))), nil)}, nil
		},
	}, tuples: [][]*value.Value{{value.Int(0)}, {value.Int(1)}}}
}

// inputs is a graph whose channel put receives tuples, ErrUnbounded of
// none.
type inputs struct {
	*modeltest.Graph
	tuples [][]*value.Value
}

func (in *inputs) Inputs(_ context.Context, _ model.State, channel string) ([][]*value.Value, error) {
	if channel != "put" {
		return nil, nil
	}
	if in.tuples == nil {
		return nil, model.ErrUnbounded
	}
	return in.tuples, nil
}

func TestTakenIsTheLeavesOfTheEdgeThePairTakesOfItsReceivedValues(t *testing.T) {
	// Setup
	m := put()
	l := model.Labelled{Edge: 0, Values: []*value.Value{value.Int(1), value.String("b")}}

	// Execute
	got, ok, err := guard.Taken(t.Context(), m, modeltest.State("s0"), l)

	// Verify
	if err != nil || !ok {
		t.Fatalf("Taken = %v, %v", ok, err)
	}
	want := guard.Leaves{Edge: 0, Received: []*value.Value{value.Int(1)}, Values: []guardtree.Conjunct{guardtree.EvaluatedOf(new(true), nil)}}
	if diff := cmp.Diff(want, got, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("Taken (-want +got):\n%s", diff)
	}
}

func TestTakenIsNoneOfTick(t *testing.T) {
	// Execute
	_, ok, err := guard.Taken(t.Context(), put(), modeltest.State("s0"), model.Labelled{Edge: -1})

	// Verify
	if err != nil || ok {
		t.Errorf("Taken = %v, %v, want none", ok, err)
	}
}

func TestOutIsTheLeavesOfEachEdgeOutOfTheStatePerTupleOfItsInputs(t *testing.T) {
	// Execute
	got, err := guard.Out(t.Context(), put(), modeltest.State("s0"))

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	want := []guard.Leaves{
		{Edge: 0, Received: []*value.Value{value.Int(0)}, Values: []guardtree.Conjunct{guardtree.EvaluatedOf(new(false), nil)}},
		{Edge: 0, Received: []*value.Value{value.Int(1)}, Values: []guardtree.Conjunct{guardtree.EvaluatedOf(new(true), nil)}},
		{Edge: 1, Received: []*value.Value{}, Values: []guardtree.Conjunct{guardtree.EvaluatedOf(new(true), nil)}},
	}
	if diff := cmp.Diff(want, got, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("Out (-want +got):\n%s", diff)
	}
}

func TestOutGivesNoneOfAnEdgeOfUnboundedInputs(t *testing.T) {
	// Setup
	m := put()
	m.tuples = nil

	// Execute
	got, err := guard.Out(t.Context(), m, modeltest.State("s0"))

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Edge != 1 {
		t.Errorf("Out = %v, want the leaves of go alone", got)
	}
}

func TestTakenAndOutRefuseAModelGivingNoLeaves(t *testing.T) {
	// Setup
	m := put()
	m.Guards = nil

	// Execute
	_, _, takenErr := guard.Taken(t.Context(), m, modeltest.State("s0"), model.Labelled{Edge: 1})
	_, outErr := guard.Out(t.Context(), m, modeltest.State("s0"))

	// Verify
	if !errors.Is(takenErr, guard.ErrNoLeaves) || !errors.Is(outErr, guard.ErrNoLeaves) {
		t.Errorf("errors = %v, %v, want ErrNoLeaves", takenErr, outErr)
	}
}
