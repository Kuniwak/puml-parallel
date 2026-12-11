package gluelaunch_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli/clitest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// holdingIDs is a diagram of the language go whose post names the ID a,
// which tells the IDs apart with no glue, and whose guard reads n, which
// only a glue that answers symmetric could judge.
func holdingIDs(t *testing.T) *core.Diagram {
	t.Helper()
	clauseOf := func(source string) clause.And {
		f, err := step2test.Clause(source)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	return &core.Diagram{Language: &core.Language{Name: "go"}, PostMode: core.PostModePredicate, States: []string{"s"}, Vars: map[string][]string{"s": {"n"}},
		Types: map[string]types.Type{"n": types.Named("ID")}, Init: "s", InitPost: clauseOf("@eq(n', \"a\")"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"}, Guard: clauseOf("$n > 0"), Post: clauseOf("@eq(n', n)"),
			Drawn: []core.Position{{Line: 7}}}}}
}

// idsChecks are checks data declaring the type ID, its values given by
// the DEFS function IDs, SYMMETRIC.
const idsChecks = `{"csdf-checks": 2, "types": {"ID": "IDs"}, "symmetric": ["ID"]}`

// judgeOn is the SymmetryJudge of idsChecks, of the glues on path.
func judgeOn(t *testing.T, path string) *gluelaunch.SymmetryJudge {
	t.Helper()
	data, err := checks.ReadData(strings.NewReader(idsChecks))
	if err != nil {
		t.Fatal(err)
	}
	env := func(name string) string {
		if name == "PATH" {
			return path
		}
		return ""
	}
	judge := gluelaunch.NewSymmetryJudge(gluelaunch.GivenGlues{}, []byte(idsChecks), data, env, io.Discard)
	t.Cleanup(func() { _ = judge.Close() })
	return judge
}

func TestSymmetryJudgeKeepsWhatItFoundWhenTheGlueDoesNotAnswerAQuestion(t *testing.T) {
	// Setup: a glue giving the types and answering nothing of symmetry.
	judge := judgeOn(t, clitest.ChecksGlue(t, "go", `{"types":{"ID":{"values":["a","b"]}},"ghosts":[],"invariants":[],"environment":{}}`))

	// Execute
	found, err := judge.Judge(holdingIDs(t))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []symmetry.Finding{
		{Why: `the literal "a" names the symmetric ID 'a', which tells the IDs apart; drop its type from SYMMETRIC or change the clause`},
		{Line: 7, Why: "the go glue does not answer symmetric", Unjudged: true},
	}
	if diff := cmp.Diff(want, found); diff != "" {
		t.Errorf("findings (-want +got):\n%s", diff)
	}
}

func TestSymmetryJudgeLeavesTheDeclarationUnjudgedWhenNoGlueGivesTheTypes(t *testing.T) {
	// Setup: none given, none on the PATH.
	judge := judgeOn(t, "")

	// Execute
	found, err := judge.Judge(holdingIDs(t))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || !found[0].Unjudged || !strings.Contains(found[0].Why, "the values of the types") {
		t.Errorf("findings = %+v, want the declaration unjudged, naming the values of the types", found)
	}
}
