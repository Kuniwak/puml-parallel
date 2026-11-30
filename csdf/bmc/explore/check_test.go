package explore

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v9/csdf/types"
)

func parsed(t *testing.T, source string) clause.And {
	t.Helper()
	if source == "" {
		return clause.And{}
	}
	f, err := clause.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// oneEdge is the diagram of the state s holding n, of the type Small, with
// the edge from s to s receiving or sending the fields of the channel c,
// each of the type Small, under guard and post.
func oneEdge(t *testing.T, fields []core.Field, guard, post string) []byte {
	t.Helper()
	chans := make([]types.Type, len(fields))
	for i := range chans {
		chans[i] = types.Named("Small")
	}
	d := &core.Diagram{States: []string{"s"}, Vars: map[string][]string{"s": {"n"}}, Types: map[string]types.Type{"n": types.Named("Small")},
		Channels: map[string][]types.Type{"c": chans}, Init: "s", InitPost: parsed(t, "@eq(n', 0)"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c", Fields: fields}, Guard: parsed(t, guard), Post: parsed(t, post)}}}
	data, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRunRefusesBeforeTheWalkWhatCsdfbmcRefuses(t *testing.T) {
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	checks := glue.Checks{Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}}}
	tests := map[string]struct {
		fields      []core.Field
		guard, post string
		want        string
	}{
		"a field named like a state variable":      {fields: []core.Field{{Name: "n"}}, post: "@eq(n', 0)", want: "names a state variable"},
		"a field sent that the step does not bind": {fields: []core.Field{{Name: "y", Send: true}}, post: "@eq(n', 0)", want: "which the step does not bind"},
		"an ∃ over any":                            {guard: "@exists(v : any) (@eq(v, n))", post: "@eq(n', 0)", want: "an ∃ ranges over the type any"},
		"a literal its type cannot hold":           {guard: "@eq(n, 5)", post: "@eq(n', 0)", want: "which no value of its type"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m, err := Load(oneEdge(t, tc.fields, tc.guard, tc.post))
			if err != nil {
				if strings.Contains(err.Error(), tc.want) {
					return
				}
				t.Fatalf("Load: %v", err)
			}

			// Execute
			_, err = Run(m, checks, &fakeSide{}, Options{MaxStates: DefaultMaxStates})

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error saying %q", err, tc.want)
			}
		})
	}
}
