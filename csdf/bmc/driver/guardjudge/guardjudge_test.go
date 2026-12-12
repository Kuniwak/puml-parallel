package guardjudge_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// forked is s0 -τ-> s1 -a-> s2 and s0 -a-> s3, each guard one leaf, true.
func forked() *modeltest.Graph {
	leaf := []guardtree.Tree{guardtree.Leaf()}
	return &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{{Src: "s0", Channel: "tau", Guard: leaf}, {Src: "s1", Channel: "a", Guard: leaf}, {Src: "s0", Channel: "a", Guard: leaf}},
		Pairs: map[string][]modeltest.Pair{
			"s0": {{Edge: 0, Next: "s1"}, {Edge: 2, Next: "s3"}},
			"s1": {{Edge: 1, Next: "s2"}},
			"s3": {modeltest.End},
		},
		Guards: func(context.Context, model.State, int, []*value.Value) ([]guardtree.Conjunct, error) {
			return []guardtree.Conjunct{guardtree.EvaluatedOf(new(true))}, nil
		},
	}
}

func TestRunPrintsALineOfTheItemsOfEachTrace(t *testing.T) {
	// Setup
	traces := []tracechk.Trace{{Name: "t1.json", Events: []string{"a", "✓"}}, {Name: "t2.json", Events: []string{"b"}}}
	var stdout bytes.Buffer

	// Execute
	err := guardjudge.Run(t.Context(), forked(), guardjudge.Options{MaxRuns: 10}, traces, &stdout)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	want := `{"trace":"t1.json","runs":1,"all":[{"edge":2,"conjunct":0,"leaf":"leaf","value":true}],"some":[]}
{"trace":"t2.json","runs":0,"all":[],"some":[]}
`
	if got := stdout.String(); got != want {
		t.Errorf("stdout = %s, want %s", got, want)
	}
}

func TestRunRefusesATraceOfMoreRunsThanTheBoundNamingIt(t *testing.T) {
	// Execute
	err := guardjudge.Run(t.Context(), forked(), guardjudge.Options{MaxRuns: 1}, []tracechk.Trace{{Name: "t.json", Events: []string{"a"}}}, &bytes.Buffer{})

	// Verify
	if !errors.Is(err, guard.ErrTooManyRuns) {
		t.Fatalf("err = %v, want ErrTooManyRuns", err)
	}
	if want := "t.json: "; len(err.Error()) < len(want) || err.Error()[:len(want)] != want {
		t.Errorf("err = %q, want it to begin %q", err, want)
	}
}

func TestRunRefusesABoundNotPositive(t *testing.T) {
	if err := guardjudge.Run(t.Context(), forked(), guardjudge.Options{}, nil, &bytes.Buffer{}); err == nil {
		t.Error("want an error")
	}
}
