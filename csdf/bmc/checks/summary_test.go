package checks

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestSummaryGivesTheTypesTheInitialValuesWhatTheGhostsAndTheInvariantsReadAndTheFunctionsOfTheEnvironment(t *testing.T) {
	// Setup
	m, err := someData(t).Module(someFunctions())
	if err != nil {
		t.Fatalf("Module: %v", err)
	}

	// Execute
	got := m.Summary()

	// Assert
	want := Summary{
		Types:       map[string]Domain{"ID": Listed(value.String("a"))},
		Environment: map[string]string{"$_0 fits": "function", "f($_0)": "function"},
		Ghosts:      []SummaryGhost{{Name: "total", Initial: value.Wire{V: value.Int(0)}, Updates: map[string][]string{"add": {"n", "total"}}}},
		Invariants:  []SummaryInvariant{{Name: "small", Reads: []string{"total"}}},
	}
	if d := cmp.Diff(want, got, cmp.AllowUnexported(Domain{}), cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
