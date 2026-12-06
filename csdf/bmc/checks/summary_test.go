package checks

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSummarySaysWhatTheGhostsAndTheInvariantsReadAndTheFunctionsOfTheEnvironment(t *testing.T) {
	// Setup
	m, err := someData(t).Module(someFunctions())
	if err != nil {
		t.Fatalf("Module: %v", err)
	}

	// Execute
	got := m.Summary()

	// Assert
	want := Summary{
		Environment: map[string]string{"$_0 fits": "function", "f($_0)": "function"},
		Ghosts:      []SummaryGhost{{Name: "total", Updates: map[string][]string{"add": {"n", "total"}}}},
		Invariants:  []SummaryInvariant{{Name: "small", Reads: []string{"total"}}},
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
