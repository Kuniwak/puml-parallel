package core_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestTermKindIsTheKindTheDiagramJSONWritesTheTermOf(t *testing.T) {
	tests := map[string]struct {
		term clause.Term
		want string
	}{
		"free":  {clause.Free{Name: "n"}, "free"},
		"bound": {clause.Bound{Index: 0}, "bound"},
		"lit":   {clause.Lit{Text: "3"}, "lit"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := core.TermKind(tt.term)

			// Assert
			if got != tt.want {
				t.Errorf("TermKind = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestFormulaKindIsTheKindTheDiagramJSONWritesTheConjunctOf(t *testing.T) {
	tests := map[string]struct {
		f    clause.Formula
		want string
	}{
		"builtin":   {clause.Builtin{Op: "empty", Args: []clause.Term{clause.Free{Name: "n"}}}, "builtin"},
		"any_value": {clause.AnyValue{Var: clause.Free{Name: "n", Primed: true}, Type: "Count"}, "any_value"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := core.FormulaKind(tt.f)

			// Assert
			if got != tt.want {
				t.Errorf("FormulaKind = %q; want %q", got, tt.want)
			}
		})
	}
}
