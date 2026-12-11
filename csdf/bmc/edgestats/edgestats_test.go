package edgestats_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/edgestats"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

func TestStatsAreWhatEachEdgeTookTheMostCheckedFirst(t *testing.T) {
	// Setup
	c := edgestats.New()
	c.Enter(0)
	c.Tried(2)
	c.Offered()
	c.Pruned("guard", 1)
	c.Conjunct()
	c.Held(1)
	c.Checked()
	c.Leave()
	other := edgestats.New()
	other.Enter(1)
	other.Tried(1)
	other.Offered()
	other.Held(1)
	other.Checked()
	other.Checked()
	other.Ranged("?l")
	other.Leave()
	c.Conjunct() // outside an edge: dropped
	c.Add(other)

	// Execute
	got, err := c.Stats(func(i int) string { return []string{"a", "b"}[i] })

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	want := []report.EdgeStats{
		{Edge: "b", Index: 1, Tried: 1, PrunedBy: map[string]int{}, GuardHeld: 1, Checked: 2, Successors: 1, Ranged: []string{"?l"}},
		{Edge: "a", Index: 0, Tried: 2, Pruned: 1, PrunedBy: map[string]int{"guard": 1}, GuardEvaluated: 1, GuardHeld: 1, Checked: 1, Successors: 1},
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("Stats (-want +got):\n%s", d)
	}
}
