package gluelaunch_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestSymmetryJudgeKeepsWhatItFoundWhenNoGlueAnswers(t *testing.T) {
	// Setup: a literal naming the ID a, found with no glue, and an atom
	// reading n, which only a glue could judge; none given, none on the
	// PATH, and the diagram records no language.
	clauseOf := func(source string) clause.And {
		f, err := step2test.Clause(source)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s"}, Vars: map[string][]string{"s": {"n"}},
		Types: map[string]types.Type{"n": types.Named("ID")}, Init: "s", InitPost: clauseOf("@eq(n', \"a\")"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"}, Guard: clauseOf("$n > 0"), Post: clauseOf("@eq(n', n)"),
			Drawn: []core.Position{{Line: 7}}}}}
	raw := `{"csdf-checks": 1, "types": {"ID": {"values": ["a", "b"]}}, "symmetric": ["ID"]}`
	data, err := checks.ReadData(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	judge := gluelaunch.NewSymmetryJudge(gluelaunch.GivenGlues{}, []byte(raw), data, func(string) string { return "" }, io.Discard)
	t.Cleanup(func() { _ = judge.Close() })

	// Execute
	found, err := judge.Judge(d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []symmetry.Finding{
		{Why: `the literal "a" names the symmetric ID 'a', which tells the IDs apart; drop its type from SYMMETRIC or change the clause`},
		{Line: 7, Why: "no glue answers it: the diagram records no language, and not one glue is given to read it in: give one glue, or record the language (csdflint -rewrite)", Unjudged: true},
	}
	if diff := cmp.Diff(want, found); diff != "" {
		t.Errorf("findings (-want +got):\n%s", diff)
	}
}
