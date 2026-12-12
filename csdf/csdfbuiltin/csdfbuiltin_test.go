package csdfbuiltin_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/csdfbuiltin"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
)

func m(kvs ...*value.Value) *value.Value { return spec.Dict(kvs...) }

func i(n int64) *value.Value { return spec.Int(n) }

// evaluated are a call of each function of the marker package the glue
// evaluates, by its spelling: cases of it, each a call and what it gives.
var evaluated = map[string]map[string]struct {
	call func() bool
	want bool
}{
	"Eq": {
		"of equals":             {func() bool { return csdfbuiltin.Eq(i(1), i(1)) }, true},
		"of an int and a float": {func() bool { return csdfbuiltin.Eq(i(1), spec.Float(1)) }, false},
	},
	"Ne": {"of two values": {func() bool { return csdfbuiltin.Ne(i(1), i(2)) }, true}},
	"In": {
		"of a key":  {func() bool { return csdfbuiltin.In(i(1), m(i(1), i(5))) }, true},
		"of no key": {func() bool { return csdfbuiltin.In(i(2), m(i(1), i(5))) }, false},
	},
	"Notin": {"of no key": {func() bool { return csdfbuiltin.Notin(i(2), m(i(1), i(5))) }, true}},
	"At":    {},
	"Update": {
		"to the value":     {func() bool { return csdfbuiltin.Update(m(i(1), i(6)), m(i(1), i(5)), i(1), i(6)) }, true},
		"to another value": {func() bool { return csdfbuiltin.Update(m(i(1), i(5)), m(i(1), i(5)), i(1), i(6)) }, false},
	},
	"Frame": {
		"agreeing but at the keys": {func() bool { return csdfbuiltin.Frame(m(i(1), i(6), i(2), i(7)), m(i(1), i(5), i(2), i(7)), i(1)) }, true},
		"adding an entry at a key": {func() bool { return csdfbuiltin.Frame(m(i(1), i(6)), m(), i(1)) }, true},
		"differing elsewhere":      {func() bool { return csdfbuiltin.Frame(m(i(1), i(6), i(2), i(8)), m(i(1), i(5), i(2), i(7)), i(1)) }, false},
	},
	"Index": {"of a key": {func() bool { return csdfbuiltin.Eq(csdfbuiltin.Index(m(i(1), i(5)), i(1)), i(5)) }, true}},
	"Field": {"of a name": {func() bool { return csdfbuiltin.Eq(csdfbuiltin.Field(m(spec.Str("n"), i(5)), "n"), i(5)) }, true}},
	"Empty": {
		"of nothing":  {func() bool { return csdfbuiltin.Empty(m()) }, true},
		"of an entry": {func() bool { return csdfbuiltin.Empty(m(i(1), i(1))) }, false},
	},
}

var names = csdfbuiltin.Names(i(0))

// byTheTools are a call of each function of the marker package only the
// tools evaluate, by its spelling.
var byTheTools = map[string]func() bool{
	"Exists":                     func() bool { return csdfbuiltin.Exists("Nat", i(0), true) },
	"Inputs":                     func() bool { return csdfbuiltin.Inputs("f", names, names) },
	"PromoteInputs":              func() bool { return csdfbuiltin.PromoteInputs(true, m(), i(0)) },
	"Promote":                    func() bool { return csdfbuiltin.Promote(m(), i(0), "a", "b", true) },
	"Create":                     func() bool { return csdfbuiltin.Create(m(), i(0), "b", true) },
	"Promote, its body left out": func() bool { return csdfbuiltin.Promote(m(), i(0), "a", "b") },
	"Create, its body left out":  func() bool { return csdfbuiltin.Create(m(), i(0), "b") },
	"Remove":                     func() bool { return csdfbuiltin.Remove(m(), i(0), "a") },
	"Join":                       func() bool { return csdfbuiltin.Join(true, true) },
	"Hide":                       func() bool { return csdfbuiltin.Hide(true, i(0)) },
	"Let":                        func() bool { return csdfbuiltin.Let(true, i(0), i(1)) },
	"AnyValue":                   func() bool { return csdfbuiltin.AnyValue(i(0), "Nat") },
}

func TestAMarkerTheGlueEvaluatesMeansItsConstruct(t *testing.T) {
	for spelling, cases := range evaluated {
		for name, tt := range cases {
			t.Run(spelling+" "+name, func(t *testing.T) {
				// Execute
				got := tt.call()

				// Assert
				if got != tt.want {
					t.Errorf("got %t, want %t", got, tt.want)
				}
			})
		}
	}
}

func TestAMarkerOnlyTheToolsEvaluatePanicsWithAValueError(t *testing.T) {
	for spelling, call := range byTheTools {
		t.Run(spelling, func(t *testing.T) {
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
}

func TestEveryConstructHasAFunctionTestedAsTheTableSaysItIsEvaluated(t *testing.T) {
	for _, c := range markers.Constructs {
		t.Run(c.Name, func(t *testing.T) {
			// Execute
			_, inEvaluated := evaluated[c.Spelling]
			_, inByTheTools := byTheTools[c.Spelling]

			// Assert
			if inEvaluated != c.Evaluable || inByTheTools == c.Evaluable {
				t.Errorf("the table says evaluable %t, but its function %s is tested as evaluated %t and by the tools %t",
					c.Evaluable, c.Spelling, inEvaluated, inByTheTools)
			}
		})
	}
}
