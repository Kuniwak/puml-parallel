package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
)

func TestReachableKeepsWhatAStepCanReachAndTheMeaning(t *testing.T) {
	// Setup: c is reached by no edge from a; d only from c.
	d := &core.Diagram{
		States: []string{"a", "b", "c", "d"},
		Vars:   map[string][]string{"c": {"x"}},
		Labels: map[string]string{"a": "A", "c": "C"},
		Init:   "a",
		Edges: []core.Edge{
			{Src: "a", Dst: "b", Event: coretest.Ev("go")},
			{Src: "c", Dst: "d", Event: coretest.Ev("lost")},
			{Src: "b", Dst: "a", Event: coretest.Ev("back")},
		},
	}
	wantStates := []string{"a", "b"}
	wantEdges := []core.Edge{d.Edges[0], d.Edges[2]}

	// Execute
	got := core.Reachable(d)

	// Assert
	if diff := cmp.Diff(wantStates, got.States); diff != "" {
		t.Errorf("States (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantEdges, got.Edges, cmp.AllowUnexported()); diff != "" {
		t.Errorf("Edges (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(map[string]string{"a": "A"}, got.Labels); diff != "" {
		t.Errorf("Labels (-want +got):\n%s", diff)
	}
	if err := got.WellFormed(); err != nil {
		t.Errorf("WellFormed() = %v, want what Reachable builds well formed", err)
	}
	full, err := coresem.Expand(d, coretest.Bits())
	if err != nil {
		t.Fatal(err)
	}
	pruned, err := coresem.Expand(got, coretest.Bits())
	if err != nil {
		t.Fatal(err)
	}
	if !ltsrefine.StableFailuresEqual(full, pruned) {
		t.Error("the meaning changed")
	}
}
