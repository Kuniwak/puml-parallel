package builtins_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

func entry(k string, v *value.Value) value.Entry { return value.Entry{Key: value.String(k), Val: v} }

func TestHoldsDecidesEachBuiltinOfItsValues(t *testing.T) {
	// Setup
	on := value.Rec("on", value.Map())
	m := value.Map(entry("a", on))
	m2 := value.Map(entry("a", on), entry("b", on))
	tests := map[string]struct {
		op     clause.Op
		states []string
		args   []*value.Value
		want   bool
	}{
		"@eq":                          {clause.OpEq, nil, []*value.Value{value.Int(1), value.Int(1)}, true},
		"@ne":                          {clause.OpNe, nil, []*value.Value{value.Int(1), value.Int(1)}, false},
		"@in of a key it has":          {clause.OpIn, nil, []*value.Value{value.String("a"), m}, true},
		"@notin of a key it has":       {clause.OpNotIn, nil, []*value.Value{value.String("a"), m}, false},
		"@empty of a map of one":       {clause.OpEmpty, nil, []*value.Value{m}, false},
		"@update":                      {clause.OpUpdate, nil, []*value.Value{m2, m, value.String("b"), on}, true},
		"@frame opening the key added": {clause.OpFrame, nil, []*value.Value{m2, m, value.String("b")}, true},
		"@frame opening no key":        {clause.OpFrame, nil, []*value.Value{m2, m}, false},
		"@at one of its states":        {clause.OpAt, []string{"off", "on"}, []*value.Value{on}, true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := builtins.Holds(tc.op, tc.states, tc.args)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Holds = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHoldsRefusesAValueOfAnotherKind(t *testing.T) {
	// Setup
	tests := map[string]struct {
		op   clause.Op
		args []*value.Value
	}{
		"@in of no map":  {clause.OpIn, []*value.Value{value.Int(1), value.Int(1)}},
		"@at of no rec":  {clause.OpAt, []*value.Value{value.Int(1)}},
		"@empty of none": {clause.OpEmpty, []*value.Value{value.Int(1)}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := builtins.Holds(tc.op, nil, tc.args)

			// Verify
			if err == nil {
				t.Error("Holds error = nil, want the value refused")
			}
		})
	}
}

func TestLookupIsTheEntryOfAKeyAndWhetherThereIsOne(t *testing.T) {
	// Setup
	m := value.Map(entry("a", value.Int(1)))

	// Execute
	got, ok, err := builtins.Lookup(m, value.String("a"))
	_, missing, err2 := builtins.Lookup(m, value.String("b"))

	// Verify
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !ok || !value.Equal(got, value.Int(1)) || missing {
		t.Errorf("Lookup = %v %v, %v; want 1 true, false", got, ok, missing)
	}
}

func TestInputsHoldSaysWhetherTheFieldsAreAValuation(t *testing.T) {
	// Setup
	valuations := [][]*value.Value{{value.Int(5), value.Int(0)}, {value.Int(5), value.Int(1)}}
	for name, c := range map[string]struct {
		fields []*value.Value
		want   bool
	}{
		"a valuation":  {[]*value.Value{value.Int(5), value.Int(1)}, true},
		"no valuation": {[]*value.Value{value.Int(5), value.Int(2)}, false},
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := builtins.InputsHold(valuations, c.fields)

			// Verify
			if got != c.want {
				t.Errorf("InputsHold = %v, want %v", got, c.want)
			}
		})
	}
}

func TestFrameIsTheBaseWithTheEntriesOfTheKeysItOpens(t *testing.T) {
	// Setup
	on := value.Rec("on", value.Map())
	base := value.Map(value.Entry{Key: value.String("a"), Val: on})
	for name, c := range map[string]struct {
		keys, entries []*value.Value
		want          *value.Value
	}{
		"an instance put":     {[]*value.Value{value.String("b")}, []*value.Value{on}, value.Map(value.Entry{Key: value.String("a"), Val: on}, value.Entry{Key: value.String("b"), Val: on})},
		"an instance removed": {[]*value.Value{value.String("a")}, []*value.Value{nil}, value.Map()},
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := builtins.Frame(base, c.keys, c.entries)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if !value.Equal(got, c.want) {
				t.Errorf("Frame = %v, want %v", got, c.want)
			}
		})
	}
}
