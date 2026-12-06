package csdfbmc_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/google/go-cmp/cmp"
)

// An atom as the Go side writes it is what the reference glue reads: a post
// atom parsed from its surface syntax gets its values after the step from
// the glue run as a command.
func TestTheGlueReadsTheAtomsTheToolsWrite(t *testing.T) {
	// Setup
	f, err := clause.Parse("$x' in ($x, $x + 1)")
	if err != nil {
		t.Fatal(err)
	}
	wire, terms, err := clause.Wire(f.Conjuncts[0].(clause.Atom))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	answers := runGlue(t,
		map[string]any{"op": "hello", "protocol": 3},
		map[string]any{"op": "post", "atom": wire, "values": [][]any{{1}}},
	)

	// Assert
	wantTerms := []clause.Term{clause.Free{Name: "x", Primed: true}, clause.Free{Name: "x"}}
	if diff := cmp.Diff(wantTerms, terms); diff != "" {
		t.Errorf("Wire terms mismatch (-want +got):\n%s", diff)
	}
	want := []map[string]any{
		{"language": "python", "protocol": float64(3), "provides": []any{"evaluation", "rendering"}, "markers": "2", "reads": []any{"1", "2"}, "supports": []any{"symmetric", "lint", "lint_function", "boundaries", "inputs", "lift", "checks", "decide", "apply", "ghosts", "invariants", "module_symmetric"}},
		{"results": []any{[]any{[]any{float64(1)}, []any{float64(2)}}}},
	}
	if diff := cmp.Diff(want, answers); diff != "" {
		t.Errorf("answers mismatch (-want +got):\n%s", diff)
	}
}
