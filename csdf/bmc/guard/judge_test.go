package guard_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
)

func TestJudgeIsTheItemsEveryRunCoversAndThoseSomeRunCovers(t *testing.T) {
	// Setup
	g := forked()
	for i := range g.Labels {
		g.Labels[i].Guard = []guardtree.Tree{guardtree.Leaf()}
	}
	item := func(edge int, v bool) guard.Item { return guard.Item{Edge: edge, Conjunct: 0, Leaf: "leaf", Value: v} }
	tests := map[string]struct {
		events          []string
		wantAll, wantSm []guard.Item
	}{
		"one run, its items all, a leaf true by the edge taken alone": {events: []string{"a", "✓"}, wantAll: []guard.Item{item(2, true)}},
		"two runs, each item of one some, a leaf false by an edge not taken": {events: []string{"a"},
			wantSm: []guard.Item{item(0, true), item(1, true), item(2, true), item(3, false)}},
		"τ past the end, its items some": {events: []string{}, wantSm: []guard.Item{item(0, true), item(3, false)}},
		"no run, no item":                {events: []string{"b"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			runs, err := guard.Replay(t.Context(), g, tc.events, 10)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			all, some, err := guard.Judge(g.Edges(), runs)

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
