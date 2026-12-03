package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func truth(b bool) *bool { return &b }

var bits = func(string) ([]*value.Value, error) { return []*value.Value{value.Int(0), value.Int(1)}, nil }

func TestGuardAsksTheGlueWhetherAnAtomHolds(t *testing.T) {
	// Setup
	side := &fakeSide{guard: func(_ clause.AtomWire, vs []*value.Value) bool { return value.Equal(vs[0], value.Int(1)) }}
	m := newAsked(side, nil, nil, bits, nil)
	a := &atom{id: 0, function: "$_0 > 0"}

	// Execute
	one, _ := m.guard(a, []*value.Value{value.Int(1)})
	zero, err := m.guard(a, []*value.Value{value.Int(0)})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !one || zero {
		t.Errorf("want true, false, got %v, %v", one, zero)
	}
}

func TestGuardKeepsNoneOfItsArgs(t *testing.T) {
	testCases := map[string]struct {
		Side func(Side) Side
	}{
		"a side":        {Side: func(s Side) Side { return s }},
		"a cached side": {Side: Cached},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var given [][]*value.Value
			side := &fakeSide{guard: func(_ clause.AtomWire, vs []*value.Value) bool {
				given = append(given, vs)
				return value.Equal(vs[0], value.Int(1))
			}}
			m := newAsked(tc.Side(side), nil, nil, bits, nil)
			a := &atom{function: "$_0 > 0", name: value.String("$_0 > 0")}
			args := []*value.Value{value.Int(1)}

			// Execute
			if _, err := m.guard(a, args); err != nil {
				t.Fatal(err)
			}
			args[0] = value.Int(0)
			zero, err := m.guard(a, args)
			if err != nil {
				t.Fatal(err)
			}
			first := given[0][0]
			args[0] = value.Int(1)
			one, err := m.guard(a, args)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !one || zero {
				t.Errorf("want true, false, got %v, %v", one, zero)
			}
			if !value.Equal(first, value.Int(1)) {
				t.Errorf("the side was first given %v, changed by the guard after it", first)
			}
		})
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
			m := newAsked(side, map[string]glue.Given{"f": tc.Given}, tc.Env, bits, nil)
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
	m := newAsked(side, map[string]glue.Given{"f": {Function: true}}, nil, bits, nil)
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
	m := newAsked(side, nil, nil, bits, nil)
	a := &atom{function: "$_0 == $_1", wire: clause.AtomWire{Primed: []bool{true, false}}}

	// Execute
	same, _ := m.postHolds(a, []*value.Value{value.Int(1), value.Int(1)})
	other, err := m.postHolds(a, []*value.Value{value.Int(0), value.Int(1)})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !same || other {
		t.Errorf("want true, false, got %v, %v", same, other)
	}
}
