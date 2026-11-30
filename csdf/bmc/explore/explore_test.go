package explore

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v9/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func ints(vs []*value.Value) []int64 {
	out := make([]int64, len(vs))
	for i, v := range vs {
		out[i] = v.BigInt().Int64()
	}
	return out
}

// printerSide answers the atoms of examples/bmc/printer_formal.puml as its
// glue does, by their text, with its TYPES.
func printerSide() *fakeSide {
	guards := map[string]func(a []int64) bool{
		"$ <= LIMIT":     func(a []int64) bool { return a[0] <= 3 },
		"$ >= $":         func(a []int64) bool { return a[0] >= a[1] },
		"$ - $ >= WASTE": func(a []int64) bool { return a[0]-a[1] >= 1 },
		"$ + $ <= CAP":   func(a []int64) bool { return a[0]+a[1] <= 6 },
	}
	posts := map[string]func(a []int64) int64{
		"$ == INITIAL":       func([]int64) int64 { return 3 },
		"$ == $ - $ - WASTE": func(a []int64) int64 { return a[0] - a[1] - 1 },
		"$ == $ + $":         func(a []int64) int64 { return a[0] + a[1] },
	}
	values := func(vs ...int64) *[]*value.Value {
		out := make([]*value.Value, len(vs))
		for i, v := range vs {
			out[i] = value.Int(v)
		}
		return &out
	}
	return &fakeSide{
		checks: glue.Checks{Types: map[string]glue.Type{
			"JobSize":    {Domain: glue.Domain{Values: values(1, 2, 3)}},
			"RefillSize": {Domain: glue.Domain{Values: values(1, 2)}},
		}},
		guard: func(a clause.AtomWire, vs []*value.Value) bool { return guards[strings.Join(a.Text, "$")](ints(vs)) },
		post: func(a clause.AtomWire, vs []*value.Value) [][]*value.Value {
			return [][]*value.Value{{value.Int(posts[strings.Join(a.Text, "$")](ints(vs)))}}
		},
	}
}

func TestRunFindsTheStatesAndTheDeadlocksOfTheDiagram(t *testing.T) {
	// Setup
	m := load(t, "../../../examples/bmc/printer_formal.json")

	// Execute
	got, err := Run(m, printerSide(), Options{})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got.States != 22 || got.Truncated {
		t.Errorf("want 22 states, untruncated, got %d, %v", got.States, got.Truncated)
	}
	var deadlocks [][]string
	for _, d := range got.Deadlocks {
		deadlocks = append(deadlocks, append([]string{d.State}, d.Trace...))
	}
	want := [][]string{
		{"printing", "印刷(枚数=3)"},
		{"printing", "印刷(枚数=1)", "排紙", "印刷(枚数=1)"},
		{"printing", "印刷(枚数=1)", "排紙", "補充(補充数=1)", "印刷(枚数=2)"},
	}
	if d := cmp.Diff(want, deadlocks); d != "" {
		t.Errorf("deadlocks (-want +got):\n%s", d)
	}
}

func TestRunStopsAddingStatesAtTheBound(t *testing.T) {
	// Setup
	m := load(t, "../../../examples/bmc/printer_formal.json")

	// Execute
	got, err := Run(m, printerSide(), Options{MaxStates: 5})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got.States != 5 || !got.Truncated {
		t.Errorf("want 5 states, truncated, got %d, %v", got.States, got.Truncated)
	}
}
