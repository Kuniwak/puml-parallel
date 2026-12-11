package explore

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// anyValueEdge is the diagram of the state s holding n, of the type typ, with
// the edge from s to s whose post is an any_value of n' over typ.
func anyValueEdge(t *testing.T, typ string) *Model {
	t.Helper()
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s"}, Vars: map[string][]string{"s": {"n"}}, Types: map[string]types.Type{"n": types.Named(typ)},
		Channels: map[string][]types.Type{"c": {}}, Init: "s", InitPost: parsed(t, "@eq(n', 0)"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"},
			Post: clause.And{Conjuncts: []clause.Formula{clause.AnyValue{Var: clause.Free{Name: "n", Primed: true}, Type: typ}}}}}}
	data, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return loaded(t, data)
}

func TestNextRangesTheVariableOfAnAnyValueOverItsType(t *testing.T) {
	// Setup
	small := &[]*value.Value{value.Int(0), value.Int(1), value.Int(2)}
	checks := protocol.Checks{Types: map[string]protocol.Type{"Small": {Domain: protocol.Domain{Values: small}}}}

	// Execute
	got, err := Next(anyValueEdge(t, "Small"), checks, &fakeSide{}, "s", atZero, 0)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Errorf("want the 3 values n' ranges over, got %v", got)
	}
}

func TestInitialRefusesAnAnyValueOverATypeItCannotEnumerate(t *testing.T) {
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	tests := map[string]struct {
		typ    string
		checks protocol.Checks
	}{
		"a type TYPES has not": {typ: "Small"},
		"a type never listed":  {typ: "Small", checks: protocol.Checks{Types: map[string]protocol.Type{"Small": {Domain: protocol.Domain{OnDemandRecord: map[string]protocol.Domain{}}}}}},
		"a record of a sampled field": {typ: "Small", checks: protocol.Checks{Types: map[string]protocol.Type{"Small": {Domain: protocol.Domain{
			Values: &[]*value.Value{value.Map(entry("a", value.Int(0))), value.Map(entry("a", value.Int(1)))},
			Record: map[string]protocol.Domain{"a": {Values: small, Beyond: []*value.Value{value.Int(2)}}}, Parts: []string{"a"}}}}}},
		"a sample of its type":                                {typ: "Small", checks: protocol.Checks{Types: map[string]protocol.Type{"Small": {Domain: protocol.Domain{Values: small}, Wider: &protocol.Domain{Values: small}}}}},
		"the type any, as an any_value rather than an exists": {typ: "any"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := anyValueEdge(t, tc.typ)

			// Execute
			_, err := Initial(m, tc.checks, &fakeSide{})

			// Assert
			var anyValueErr *AnyValueError
			if !errors.As(err, &anyValueErr) {
				t.Fatalf("got %v, want an AnyValueError", err)
			}
			if anyValueErr.Where != "s --> s : c" || anyValueErr.Type != tc.typ {
				t.Errorf("got %v, want it to name the edge and the type", err)
			}
		})
	}
}
