package explore_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v13/csdf/core"
	"github.com/Kuniwak/puml-parallel/v13/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v13/tools/pipetest"
	"github.com/google/go-cmp/cmp"
)

// composition is a worked example of examples/bmc a composing tool makes:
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
// as examples/bmc/user_vending_machine_formal.puml records it, with the
// channels hidden hidden after it, if any.
func composed(hidden string) func(*testing.T, []string) string {
	return func(t *testing.T, glue []string) string {
		args := append(append([]string{}, glue...), "-sync", vendingSync, root+"/examples/bmc/user_formal.puml", root+"/examples/bmc/vending_machine_formal.puml")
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
	"attempts":                    {json: promoted(root + "/examples/bmc/attempts/ATTEMPTS.puml"), ex: examples["attempts"]},
	"members":                     {json: promoted(root + "/examples/bmc/promote/MEMBERS.puml"), ex: examples["members"]},
	"modes":                       {json: promoted(root + "/examples/bmc/promote/MODES.puml"), ex: examples["modes"]},
	"receipts":                    {json: promoted(root + "/examples/bmc/promote/RECEIPTS.puml"), ex: examples["receipts"]},
}

// holdsConstructs says whether a clause of the diagram JSON data holds a
// builtin or an ∃ rather than only atoms.
func holdsConstructs(t *testing.T, data []byte) bool {
	t.Helper()
	doc, err := core.ReadDiagramDoc(data)
	if err != nil {
		t.Fatal(err)
	}
	clauses, err := doc.Clauses()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range clauses {
		for _, c := range f.Conjuncts {
			if _, atom := c.(clause.Atom); !atom {
				return true
			}
		}
	}
	return false
}

func TestEveryCompositionGivenAGlueWritesItsConstructsAsMarkers(t *testing.T) {
	for name, c := range compositions {
		for _, glue := range gluetest.PythonGlues(root) {
			t.Run(name+" "+glue.Name, func(t *testing.T) {
				glue.Require(t)

				// Execute
				got := []byte(c.json(t, glue.Args))

				// Assert
				doc, err := core.ReadDiagramDoc(got)
				if err != nil {
					t.Fatal(err)
				}
				if doc.Language == nil || *doc.Language != (core.Language{Name: "python", Version: "1"}) {
					t.Errorf("the language recorded is %v", doc.Language)
				}
				if holdsConstructs(t, got) {
					t.Error("a clause holds a builtin or an ∃, not a marker")
				}
			})
		}
	}
}

func TestEveryCompositionGivenAGlueWalksAsItsCompositionWithBuiltinsWalks(t *testing.T) {
	glue := gluetest.PythonGlues(root)[0]
	for name, c := range compositions {
		t.Run(name, func(t *testing.T) {
			// Setup
			glue.Require(t)
			builtins := []byte(c.json(t, nil))
			markers := []byte(c.json(t, glue.Args))
			want := pythonOutcome(t, builtins, c.ex)

			// Execute
			got := pythonOutcome(t, markers, c.ex)

			// Assert
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-builtins +markers):\n%s", d)
			}
		})
	}
}
