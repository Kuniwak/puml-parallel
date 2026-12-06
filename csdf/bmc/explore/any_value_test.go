package explore

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// anyValueEdge is the diagram of the state s holding n, of the type typ, with
// the edge from s to s whose post is an any_value of n' over typ.
func anyValueEdge(t *testing.T, typ string) *Model {
	t.Helper()
	d := &core.Diagram{States: []string{"s"}, Vars: map[string][]string{"s": {"n"}}, Types: map[string]types.Type{"n": types.Named(typ)},
		Channels: map[string][]types.Type{"c": {}}, Init: "s", InitPost: parsed(t, "@eq(n', 0)"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"},
			Post: clause.And{Conjuncts: []clause.Formula{clause.AnyValue{Var: clause.Free{Name: "n", Primed: true}, Type: typ}}}}}}
	data, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return loaded(t, data)
}

func TestRunRangesTheVariableOfAnAnyValueOverItsType(t *testing.T) {
	// Setup
	small := &[]*value.Value{value.Int(0), value.Int(1), value.Int(2)}
	checks := glue.Checks{Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}}}

	// Execute
	got, err := Run(anyValueEdge(t, "Small"), checks, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got.States != 3 {
		t.Errorf("want the 3 states n' ranges over, got %d", got.States)
	}
}

func TestRunRefusesBeforeTheWalkAnAnyValueOverATypeItCannotEnumerate(t *testing.T) {
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	tests := map[string]glue.Checks{
		"a type TYPES has not": {},
		"a type never listed":  {Types: map[string]glue.Type{"Small": {Domain: glue.Domain{OnDemandRecord: map[string]glue.Domain{}}}}},
		"a record of a sampled field": {Types: map[string]glue.Type{"Small": {Domain: glue.Domain{
			Values: &[]*value.Value{value.Map(entry("a", value.Int(0))), value.Map(entry("a", value.Int(1)))},
			Record: map[string]glue.Domain{"a": {Values: small, Beyond: []*value.Value{value.Int(2)}}}, Parts: []string{"a"}}}}},
		"a sample of its type": {Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}, Wider: &glue.Domain{Values: small}}}},
	}
	for name, checks := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Run(anyValueEdge(t, "Small"), checks, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates})

			// Assert
			var anyValueErr *AnyValueError
			if !errors.As(err, &anyValueErr) {
				t.Fatalf("got %v, want an AnyValueError", err)
			}
			if anyValueErr.Where != "s --> s : c (line 0)" || anyValueErr.Type != "Small" {
				t.Errorf("got %v, want it to name the edge and the type", err)
			}
		})
	}
}

func TestRunRefusesAnAnyValueOverTheTypeAnyAsAnAnyValueNotAsAnExists(t *testing.T) {
	// Execute
	_, err := Run(anyValueEdge(t, "any"), glue.Checks{}, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates})

	// Assert
	var anyValueErr *AnyValueError
	if !errors.As(err, &anyValueErr) {
		t.Fatalf("got %v, want an AnyValueError", err)
	}
}
