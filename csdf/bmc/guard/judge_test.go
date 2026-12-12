package guard_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
)

func TestJudgeIsTheItemsEveryRunCoversAndThoseSomeRunCovers(t *testing.T) {
	// Setup: edges of a guard of one leaf each.
	leaf := []guardtree.Tree{guardtree.Leaf()}
	edges := []model.Edge{{Guard: leaf}, {Guard: leaf}, {Guard: leaf}, {Guard: leaf}}
	valued := func(edge int, v bool) guard.Leaves {
		return guard.Leaves{Edge: edge, Received: []*value.Value{}, Values: []guardtree.Conjunct{guardtree.EvaluatedOf(new(v))}}
	}
	taken := func(edge int, v bool) *guard.Leaves { l := valued(edge, v); return &l }
	item := func(edge int, v bool) guard.Item { return guard.Item{Edge: edge, Conjunct: 0, Leaf: "leaf", Value: v} }
	tests := map[string]struct {
		runs            []guard.Run
		wantAll, wantSm []guard.Item
	}{
		"one run, its items all, a leaf true by the edge taken alone": {
			runs:    []guard.Run{{Steps: []guard.Step{{Out: []guard.Leaves{valued(0, true), valued(2, true)}, Taken: taken(2, true)}, {}}}},
			wantAll: []guard.Item{item(2, true)}},
		"two runs, each item of one some, a leaf false by an edge not taken": {
			runs: []guard.Run{
				{Steps: []guard.Step{{Taken: taken(0, true)}, {Out: []guard.Leaves{valued(1, true), valued(3, false)}, Taken: taken(1, true)}, {}}},
				{Steps: []guard.Step{{Taken: taken(2, true)}, {}}},
			},
			wantSm: []guard.Item{item(0, true), item(1, true), item(2, true), item(3, false)}},
		"an item every run stopping at the end covers, all": {
			runs: []guard.Run{
				{Steps: []guard.Step{{Taken: taken(2, false)}, {}}},
				{Steps: []guard.Step{{Taken: taken(2, false)}, {Out: []guard.Leaves{valued(3, false)}}}},
			},
			wantAll: []guard.Item{item(2, false)}, wantSm: []guard.Item{item(3, false)}},
		"a run past the end, its items some alone": {
			runs: []guard.Run{
				{Steps: []guard.Step{{}}},
				{Steps: []guard.Step{{Taken: taken(0, true)}, {Out: []guard.Leaves{valued(3, false)}}}, AfterEnd: true},
			},
			wantSm: []guard.Item{item(0, true), item(3, false)}},
		"no run, no item": {runs: []guard.Run{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			all, some, err := guard.Judge(edges, tc.runs)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.wantAll, all); diff != "" {
				t.Errorf("all (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantSm, some); diff != "" {
				t.Errorf("some (-want +got):\n%s", diff)
			}
		})
	}
}
