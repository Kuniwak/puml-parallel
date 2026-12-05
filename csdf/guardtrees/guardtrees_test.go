package guardtrees_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtrees"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/google/go-cmp/cmp"
)

func TestTreesTakesAConjunctThatIsNoAtomAsOneLeafAndWarnsOfIt(t *testing.T) {
	// Setup
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	cmd := exec.Command(python, "-E", "-s", "-B", "-m", "csdfbmc.python_glue")
	cmd.Dir = "../.."
	c, err := glue.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	bs, err := os.ReadFile("../../examples/csdfirbmc/printer_formal.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.UnmarshalDiagram(bs)
	if err != nil {
		t.Fatal(err)
	}
	d.Edges[0].Guard.Conjuncts = append(d.Edges[0].Guard.Conjuncts, clause.Exists{Type: "Nat", Body: clause.And{}})

	// Execute
	got, warnings, err := guardtrees.Trees(c, d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	leaf := ircover.Tree{Leaf: true}
	want := [][]ircover.Tree{{leaf, leaf, leaf}, {leaf}, {leaf}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
	wantWarnings := []string{`conjunct 2 of the guard of edge "idle --> printing : 印刷?枚数 (L14)" is not an atom: one leaf, not asked of the glue`}
	if diff := cmp.Diff(wantWarnings, warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}
