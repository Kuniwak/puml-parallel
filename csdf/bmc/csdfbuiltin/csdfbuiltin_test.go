package csdfbuiltin_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/csdfbuiltin"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

func m(kvs ...*value.Value) *value.Value { return spec.Dict(kvs...) }

func i(n int64) *value.Value { return spec.Int(n) }

func TestAMarkerTheGlueEvaluatesMeansItsConstruct(t *testing.T) {
	tests := map[string]struct {
		got, want bool
	}{
		"eq of equals":                     {csdfbuiltin.Eq(i(1), i(1)), true},
		"eq of an int and a float":         {csdfbuiltin.Eq(i(1), spec.Float(1)), false},
		"ne":                               {csdfbuiltin.Ne(i(1), i(2)), true},
		"in of a key":                      {csdfbuiltin.In(i(1), m(i(1), i(5))), true},
		"in of no key":                     {csdfbuiltin.In(i(2), m(i(1), i(5))), false},
		"notin of no key":                  {csdfbuiltin.Notin(i(2), m(i(1), i(5))), true},
		"update":                           {csdfbuiltin.Update(m(i(1), i(6)), m(i(1), i(5)), i(1), i(6)), true},
		"update of another value":          {csdfbuiltin.Update(m(i(1), i(5)), m(i(1), i(5)), i(1), i(6)), false},
		"frame agreeing but at the keys":   {csdfbuiltin.Frame(m(i(1), i(6), i(2), i(7)), m(i(1), i(5), i(2), i(7)), i(1)), true},
		"frame of an entry added at a key": {csdfbuiltin.Frame(m(i(1), i(6)), m(), i(1)), true},
		"frame differing elsewhere":        {csdfbuiltin.Frame(m(i(1), i(6), i(2), i(8)), m(i(1), i(5), i(2), i(7)), i(1)), false},
		"empty":                            {csdfbuiltin.Empty(m()), true},
		"empty of an entry":                {csdfbuiltin.Empty(m(i(1), i(1))), false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Assert
			if tt.got != tt.want {
				t.Errorf("got %t, want %t", tt.got, tt.want)
			}
		})
	}
}

func TestAMarkerOnlyTheToolsEvaluatePanicsWithAValueError(t *testing.T) {
	names := csdfbuiltin.Names(i(0))
	tests := map[string]func() bool{
		"Exists":        func() bool { return csdfbuiltin.Exists("Nat", i(0), true) },
		"Apply":         func() bool { return csdfbuiltin.Apply("f", names, names, names, csdfbuiltin.Pairs(names)) },
		"Inputs":        func() bool { return csdfbuiltin.Inputs("f", names, names) },
		"PromoteInputs": func() bool { return csdfbuiltin.PromoteInputs(true, m(), i(0)) },
		"Promote":       func() bool { return csdfbuiltin.Promote(true, m(), i(0)) },
		"Create":        func() bool { return csdfbuiltin.Create(true, m(), i(0)) },
		"Remove":        func() bool { return csdfbuiltin.Remove(m(), i(0)) },
		"Join":          func() bool { return csdfbuiltin.Join(true, true) },
		"Hide":          func() bool { return csdfbuiltin.Hide(true, i(0)) },
	}
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			var err error
			func() {
				defer spec.Catch(&err)
				call()
			}()

			// Assert
			var e *spec.Error
			if !errors.As(err, &e) || e.Kind != spec.ValueError {
				t.Errorf("got %v, want a ValueError", err)
			}
		})
	}
	for _, c := range gomarkers.Constructs {
		if _, ok := tests[c.Spelling]; !ok && !evaluable[c.Spelling] {
			t.Errorf("the construct %s has no function in the marker package's tests", c.Name)
		}
	}
}

// evaluable are the spellings of the constructs the glue evaluates.
var evaluable = map[string]bool{"Eq": true, "Ne": true, "In": true, "Notin": true, "At": true, "Update": true, "Frame": true, "Empty": true}
