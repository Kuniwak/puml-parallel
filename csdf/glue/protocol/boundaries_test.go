package protocol_test

import (
	"os/exec"
	"strings"
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

func TestBoundariesAsksTheGlueForTheTruthStructureOfAGuardAtom(t *testing.T) {
	leaf := func() protocol.Tree { return protocol.Tree{Leaf: &protocol.Leaf{}} }
	type testCase struct {
		Glue    func(testing.TB) *exec.Cmd
		Atom    string
		Want    *protocol.Tree
		WantErr string
	}
	testCases := map[string]testCase{
		"nested or, and and not": {
			Glue: bmcgluetest.PythonGlue,
			Atom: "($x > 0 or not $y) and $z",
			Want: &protocol.Tree{And: []protocol.Tree{{Or: []protocol.Tree{leaf(), {Not: &protocol.Tree{Leaf: &protocol.Leaf{}}}}}, leaf()}},
		},
		"a single condition":          {Glue: bmcgluetest.PythonGlue, Atom: "$x > 0", Want: &protocol.Tree{Leaf: &protocol.Leaf{}}},
		"an atom not of the language": {Glue: bmcgluetest.PythonGlue, Atom: "$x >>> 0", Want: nil},
		"a glue whose hello does not list it": {
			Glue: func(testing.TB) *exec.Cmd {
				return bmcgluetest.Fake(`{"language": "fake", "protocol": 3, "supports": ["lint"]}`, `{"tree": null}`)
			},
			Atom:    "$x > 0",
			WantErr: "the fake glue does not answer boundaries",
		},
		"an empty or": {
			Glue: func(testing.TB) *exec.Cmd {
				return bmcgluetest.Fake(`{"language": "fake", "protocol": 3, "supports": ["boundaries"]}`, `{"tree": {"or": []}}`)
			},
			Atom:    "$x > 0",
			WantErr: "an or of no operands",
		},
		"an empty and under not": {
			Glue: func(testing.TB) *exec.Cmd {
				return bmcgluetest.Fake(`{"language": "fake", "protocol": 3, "supports": ["boundaries"]}`, `{"tree": {"not": {"and": []}}}`)
			},
			Atom:    "$x > 0",
			WantErr: "an and of no operands",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(tc.Glue(t))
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
			if diff := cmp.Diff(tc.Want, got, cmp.Comparer(func(a, b protocol.Leaf) bool { return true })); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
