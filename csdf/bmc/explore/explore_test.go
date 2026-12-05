package explore

import (
	"errors"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func ints(vs []*value.Value) []int64 {
	out := make([]int64, len(vs))
	for i, v := range vs {
		out[i] = v.BigInt().Int64()
	}
	return out
}

// printerSide answers the atoms of examples/csdfirbmc/printer_formal.puml as its
// glue does, by their text, with its TYPES.
func printerSide() (glue.Checks, *fakeSide) {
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
	checks := glue.Checks{Types: map[string]glue.Type{
		"JobSize":    {Domain: glue.Domain{Values: values(1, 2, 3)}},
		"RefillSize": {Domain: glue.Domain{Values: values(1, 2)}},
	}}
	return checks, &fakeSide{
		guard: func(a clause.AtomWire, vs []*value.Value) bool { return guards[strings.Join(a.Text, "$")](ints(vs)) },
		post: func(a clause.AtomWire, vs []*value.Value) [][]*value.Value {
			return [][]*value.Value{{value.Int(posts[strings.Join(a.Text, "$")](ints(vs)))}}
		},
	}
}

func TestRunFindsTheStatesAndTheDeadlocksOfTheDiagram(t *testing.T) {
	testCases := map[string]struct {
		MaxStates     int
		WantStates    int
		WantTruncated bool
		WantDeadlocks [][]string
	}{
		"every state": {MaxStates: report.DefaultMaxStates, WantStates: 22, WantDeadlocks: [][]string{
			{"printing", "印刷(枚数=3)"},
			{"printing", "印刷(枚数=1)", "排紙", "印刷(枚数=1)"},
			{"printing", "印刷(枚数=1)", "排紙", "補充(補充数=1)", "印刷(枚数=2)"},
		}},
		"up to the bound": {MaxStates: 5, WantStates: 5, WantTruncated: true, WantDeadlocks: [][]string{
			{"printing", "印刷(枚数=3)"},
		}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := load(t, "testdata/printer_formal.json")
			checks, side := printerSide()

			// Execute
			got, err := Run(m, checks, side, Options{MaxStates: tc.MaxStates})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got.States != tc.WantStates || got.Truncated != tc.WantTruncated {
				t.Errorf("want %d states, truncated %v, got %d, %v", tc.WantStates, tc.WantTruncated, got.States, got.Truncated)
			}
			var deadlocks [][]string
			for _, d := range got.Deadlocks {
				deadlocks = append(deadlocks, append([]string{d.State}, d.Trace...))
			}
			if d := cmp.Diff(tc.WantDeadlocks, deadlocks); d != "" {
				t.Errorf("deadlocks (-want +got):\n%s", d)
			}
		})
	}
}

func TestRunRefusesABoundThatIsNotPositive(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()

	// Execute
	_, err := Run(m, checks, side, Options{})

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}

func TestRunRefusesAnEnvironmentItCannotDecide(t *testing.T) {
	testCases := map[string]struct {
		Declared  map[string]glue.Given
		Env       map[string]bool
		Want      error
		Functions []string
	}{
		"Env naming an undeclared function": {Env: map[string]bool{"g": true}, Want: &UndeclaredError{}, Functions: []string{"g"}},
		"a declared function nothing gives": {Declared: map[string]glue.Given{"f": {}, "e": {}}, Want: &UndecidedError{}, Functions: []string{"e", "f"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := load(t, "testdata/printer_formal.json")
			checks, side := printerSide()
			checks.Environment = tc.Declared

			// Execute
			_, err := Run(m, checks, side, Options{MaxStates: report.DefaultMaxStates, Env: tc.Env})

			// Assert
			var functions []string
			var undeclared *UndeclaredError
			var undecided *UndecidedError
			switch {
			case errors.As(err, &undeclared):
				functions = undeclared.Functions
			case errors.As(err, &undecided):
				functions = undecided.Functions
			default:
				t.Fatalf("want %T, got %v", tc.Want, err)
			}
			if reflect.TypeOf(tc.Want) != reflect.TypeOf(errors.Unwrap(err)) || !slices.Equal(functions, tc.Functions) {
				t.Errorf("want %T of %v, got %v", tc.Want, tc.Functions, err)
			}
		})
	}
}
