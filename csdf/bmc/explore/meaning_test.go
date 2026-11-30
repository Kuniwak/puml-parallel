package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v9/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func truth(b bool) *bool { return &b }

var bits = func(string) ([]*value.Value, error) { return []*value.Value{value.Int(0), value.Int(1)}, nil }

func TestGuardAsksTheGlueOncePerListOfValues(t *testing.T) {
	// Setup
	side := &fakeSide{guard: func(_ clause.AtomWire, vs []*value.Value) bool { return value.Equal(vs[0], value.Int(1)) }}
	m := newAsked(side, nil, nil, bits)
	a := &atom{id: 0, function: "$_0 > 0"}

	// Execute
	first, _ := m.guard(a, []*value.Value{value.Int(1)})
	again, _ := m.guard(a, []*value.Value{value.Int(1)})
	other, err := m.guard(a, []*value.Value{value.Int(0)})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !first || !again || other || side.asked != 2 {
		t.Errorf("want true, true, false in 2 requests, got %v, %v, %v in %d", first, again, other, side.asked)
	}
}

func TestTheEnvironmentDecidesTheFunctionsItDeclares(t *testing.T) {
	testCases := map[string]struct {
		Given glue.Given
		Env   map[string]bool
		Want  bool
	}{
		"a truth value":          {Given: glue.Given{Truth: truth(true)}, Want: true},
		"a function":             {Given: glue.Given{Function: true}, Want: false},
		"nothing, left to --env": {Given: glue.Given{}, Env: map[string]bool{"f": true}, Want: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			side := &fakeSide{decide: func(string, []*value.Value) *bool { return truth(false) }}
			m := newAsked(side, map[string]glue.Given{"f": tc.Given}, tc.Env, bits)
			a := &atom{function: "f"}

			// Execute
			got, err := m.guard(a, nil)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !m.ofEnvironment(a) || got != tc.Want {
				t.Errorf("want of the environment and %v, got %v", tc.Want, got)
			}
		})
	}
}

func TestPostOfTheEnvironmentRangesOverTheTypesOfTheValuesAfterTheStep(t *testing.T) {
	// Setup
	side := &fakeSide{decide: func(_ string, vs []*value.Value) *bool { return truth(!value.Equal(vs[0], vs[1])) }}
	m := newAsked(side, map[string]glue.Given{"f": {Function: true}}, nil, bits)
	a := &atom{function: "f", wire: clause.AtomWire{Primed: []bool{false, true}}}

	// Execute
	got, err := m.post(a, []*value.Value{value.Int(0)}, []string{"Bit"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([][]*value.Value{{value.Int(1)}}, got, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestPostHoldsOfTheGlueWhenThePostAllowsTheValuesAfterTheStep(t *testing.T) {
	// Setup
	side := &fakeSide{post: func(_ clause.AtomWire, vs []*value.Value) [][]*value.Value {
		return [][]*value.Value{{vs[0]}}
	}}
	m := newAsked(side, nil, nil, bits)
	a := &atom{function: "$_0 == $_1", wire: clause.AtomWire{Primed: []bool{true, false}}}

	// Execute
	same, _ := m.postHolds(a, []*value.Value{value.Int(1), value.Int(1)})
	other, err := m.postHolds(a, []*value.Value{value.Int(0), value.Int(1)})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !same || other || side.asked != 1 {
		t.Errorf("want true, false in 1 request, got %v, %v in %d", same, other, side.asked)
	}
}
