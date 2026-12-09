package explore_test

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/pipetest"
)

// composition is a worked example of examples/csdfirbmc a composing tool makes:
// the diagram JSON its pipeline prints, given the composing tools' glue
// arguments glue, and the example whose checks module walks it.
type composition struct {
	json func(t *testing.T, glue []string) string
	ex   example
}

// promoted is the expansion of the global diagram at path.
func promoted(path string) func(*testing.T, []string) string {
	return func(t *testing.T, glue []string) string {
		return pipetest.ExpandedJSON(t, path, "", glue...)
	}
}

const vendingSync = "insert;showAvailable;showPurchasable;choose;drop"

// composed is the parallel composition of the user and the vending machine,
// as csdf/bmc/explore/testdata/user_vending_machine_formal.puml records it, with the
// channels hidden hidden after it, if any.
func composed(hidden string) func(*testing.T, []string) string {
	return func(t *testing.T, glue []string) string {
		args := append(append([]string{}, glue...), "-sync", vendingSync, root+"/csdf/bmc/explore/testdata/user_formal.puml", root+"/csdf/bmc/explore/testdata/vending_machine_formal.puml")
		puml := pipetest.Pipe(t, pipetest.Parallel, args, "")
		if hidden != "" {
			puml = pipetest.Pipe(t, pipetest.Hide, append(append([]string{}, glue...), "-channels", hidden, "-"), puml)
		}
		return pipetest.ExpandedJSON(t, "-", puml, glue...)
	}
}

var compositions = map[string]composition{
	"user_vending_machine":        {json: composed(""), ex: examples["user_vending_machine"]},
	"user_vending_machine hidden": {json: composed("choose"), ex: examples["user_vending_machine"]},
	"attempts":                    {json: promoted(root + "/examples/csdfirbmc/attempts/ATTEMPTS.puml"), ex: examples["attempts"]},
	"members":                     {json: promoted(root + "/csdf/bmc/explore/testdata/promote/MEMBERS.puml"), ex: examples["members"]},
	"modes":                       {json: promoted(root + "/csdf/bmc/explore/testdata/promote/MODES.puml"), ex: examples["modes"]},
	"receipts":                    {json: promoted(root + "/examples/csdfirbmc/promote/RECEIPTS.puml"), ex: examples["receipts"]},
}

// holdsConstructs says whether a clause of the diagram JSON data holds a
// builtin or an ∃ rather than only atoms.
func holdsConstructs(t *testing.T, data []byte) bool {
	t.Helper()
	doc, err := core.ReadDiagramDoc(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	clauses, err := doc.Clauses()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range clauses {
		needs, err := clause.NeedsStep2(f)
		if err != nil {
			t.Fatal(err)
		}
		if needs {
			return true
		}
	}
	return false
}

func TestEveryCompositionGivenAGlueWritesItsConstructsLiftedInItsJSON(t *testing.T) {
	for name, c := range compositions {
		for _, glue := range gluetest.PythonGlues(root) {
			t.Run(name+" "+glue.Name, func(t *testing.T) {
				glue.Require(t)

				// Execute
				got := []byte(c.json(t, glue.Args))

				// Assert
				doc, err := core.ReadDiagramDoc(bytes.NewReader(got))
				if err != nil {
					t.Fatal(err)
				}
				if doc.Language == nil || *doc.Language != (core.Language{Name: "python", Version: "2"}) {
					t.Errorf("the language recorded is %v", doc.Language)
				}
				if !holdsConstructs(t, got) {
					t.Error("no clause holds a builtin or an ∃: the JSON holds markers")
				}
				if _, err := core.ReadDiagram(bytes.NewReader(got)); err != nil {
					t.Errorf("the JSON is not read without a lift: %v", err)
				}
			})
		}
	}
}
