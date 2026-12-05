package glue_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func TestBoundariesAsksTheGlueForTheTruthStructureOfAGuardAtom(t *testing.T) {
	leaf := func() glue.Tree { return glue.Tree{Leaf: &glue.Leaf{}} }
	type testCase struct {
		Atom string
		Want *glue.Tree
	}
	testCases := map[string]testCase{
		"nested or, and and not": {
			Atom: "($x > 0 or not $y) and $z",
			Want: &glue.Tree{And: []glue.Tree{{Or: []glue.Tree{leaf(), {Not: &glue.Tree{Leaf: &glue.Leaf{}}}}}, leaf()}},
		},
		"a single condition":          {Atom: "$x > 0", Want: &glue.Tree{Leaf: &glue.Leaf{}}},
		"an atom not of the language": {Atom: "$x >>> 0", Want: nil},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := glue.Start(pythonGlue(t))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			got, err := c.Boundaries(wire(t, tc.Atom))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got, cmp.Comparer(func(a, b glue.Leaf) bool { return true })); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestBoundariesRefusesAGlueWhoseHelloDoesNotListIt(t *testing.T) {
	// Setup
	c, err := glue.Start(exec.Command("sh", "-c", `read line; echo '{"language": "fake", "protocol": 3, "supports": ["lint"]}'; cat >/dev/null`))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	_, err = c.Boundaries(clause.AtomWire{Text: []string{"x"}, Holes: []int{}, Primed: []bool{}})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the fake glue does not answer boundaries") {
		t.Errorf("want an error naming the glue, got %v", err)
	}
}
