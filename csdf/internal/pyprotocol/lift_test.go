package pyprotocol_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

func TestConjunctsOfAreTheTopLevelConjunctsOfAFormNestedAndFlattened(t *testing.T) {
	tests := map[string]struct {
		form string
		want string
	}{
		"a form that is no and": {`{"empty": [{"arg": 0}]}`, `[{"empty": [{"arg": 0}]}]`},
		"an and":                {`{"and": [{"empty": [{"arg": 0}]}, {"atom": 1}]}`, `[{"empty": [{"arg": 0}]}, {"atom": 1}]`},
		"a nested and":          {`{"and": [{"atom": 1}, {"and": [{"atom": 2}, {"atom": 3}]}]}`, `[{"atom": 1}, {"atom": 2}, {"atom": 3}]`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := pyprotocol.ConjunctsOf(pyvalue.MustLoads(tt.form))

			// Assert
			if g := pyvalue.Dumps(pyvalue.List(got)); g != tt.want {
				t.Errorf("got %s, want %s", g, tt.want)
			}
		})
	}
}

func TestLiftAnswerCarriesTheConjunctsOfTheFormLiftedAnInnerAtomAsItIsAnyOtherRendered(t *testing.T) {
	render := func(form any) (any, error) { return pyvalue.Obj("rendered", form), nil }
	tests := map[string]struct {
		lifted any
		want   string
	}{
		"an atom kept opaque": {nil, `{"lifted": null}`},
		"an and of a construct and an atom": {pyvalue.MustLoads(`{"and": [{"empty": [{"arg": 0}]}, {"atom": "a"}]}`),
			`{"lifted": {"and": [{"empty": [{"arg": 0}]}, {"atom": "a"}]}, "conjuncts": [{"rendered": {"empty": [{"arg": 0}]}}, "a"]}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyprotocol.LiftAnswer(tt.lifted, render)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if g := pyvalue.Dumps(got); g != tt.want {
				t.Errorf("got %s, want %s", g, tt.want)
			}
		})
	}
}
