package explore

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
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
func printerSide() (protocol.Checks, *fakeSide) {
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
	checks := protocol.Checks{Types: map[string]protocol.Type{
		"JobSize":    {Domain: protocol.Domain{Values: values(1, 2, 3)}},
		"RefillSize": {Domain: protocol.Domain{Values: values(1, 2)}},
	}}
	return checks, &fakeSide{
		guard: func(a clause.AtomWire, vs []*value.Value) bool { return guards[strings.Join(a.Text, "$")](ints(vs)) },
		post: func(a clause.AtomWire, vs []*value.Value) [][]*value.Value {
			return [][]*value.Value{{value.Int(posts[strings.Join(a.Text, "$")](ints(vs)))}}
		},
	}
}

func TestInitialRefusesAnEnvironmentItCannotDecide(t *testing.T) {
	testCases := map[string]struct {
		Declared  map[string]protocol.Given
		Want      error
		Functions []string
	}{
		"a declared function nothing gives": {Declared: map[string]protocol.Given{"f": {}, "e": {}}, Want: &UndecidedError{}, Functions: []string{"e", "f"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := load(t, "testdata/printer_formal.json")
			checks, side := printerSide()
			checks.Environment = tc.Declared

			// Execute
			_, err := Initial(m, checks, side)

			// Assert
			var functions []string
			var undecided *UndecidedError
			switch {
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
