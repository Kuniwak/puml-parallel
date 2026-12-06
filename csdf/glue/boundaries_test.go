package glue_test

import (
	"os/exec"
	"strings"
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// fakeBoundariesGlue is a glue whose hello lists supports and that answers every
// request after it with answer.
func fakeBoundariesGlue(supports, answer string) func(testing.TB) *exec.Cmd {
	return func(testing.TB) *exec.Cmd {
		hello := `{"language": "fake", "protocol": 3, "supports": [` + supports + `]}`
		return exec.Command("sh", "-c", `read line; echo '`+hello+`'; while read line; do echo '`+answer+`'; done`)
	}
}

func TestBoundariesAsksTheGlueForTheTruthStructureOfAGuardAtom(t *testing.T) {
	leaf := func() glue.Tree { return glue.Tree{Leaf: &glue.Leaf{}} }
	type testCase struct {
		Glue    func(testing.TB) *exec.Cmd
		Atom    string
		Want    *glue.Tree
		WantErr string
	}
	testCases := map[string]testCase{
		"nested or, and and not": {
			Glue: bmcgluetest.PythonGlue,
			Atom: "($x > 0 or not $y) and $z",
			Want: &glue.Tree{And: []glue.Tree{{Or: []glue.Tree{leaf(), {Not: &glue.Tree{Leaf: &glue.Leaf{}}}}}, leaf()}},
		},
		"a single condition":          {Glue: bmcgluetest.PythonGlue, Atom: "$x > 0", Want: &glue.Tree{Leaf: &glue.Leaf{}}},
		"an atom not of the language": {Glue: bmcgluetest.PythonGlue, Atom: "$x >>> 0", Want: nil},
		"a glue whose hello does not list it": {
			Glue:    fakeBoundariesGlue(`"lint"`, `{"tree": null}`),
			Atom:    "$x > 0",
			WantErr: "the fake glue does not answer boundaries",
		},
		"an empty or": {
			Glue:    fakeBoundariesGlue(`"boundaries"`, `{"tree": {"or": []}}`),
			Atom:    "$x > 0",
			WantErr: "an or of no operands",
		},
		"an empty and under not": {
			Glue:    fakeBoundariesGlue(`"boundaries"`, `{"tree": {"not": {"and": []}}}`),
			Atom:    "$x > 0",
			WantErr: "an and of no operands",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := glue.Start(tc.Glue(t))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			got, err := c.Boundaries(wire(t, tc.Atom))

			// Assert
			if tc.WantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
					t.Errorf("want an error holding %q, got %v", tc.WantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got, cmp.Comparer(func(a, b glue.Leaf) bool { return true })); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
