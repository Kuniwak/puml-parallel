package guardtrees_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtrees"
	"github.com/google/go-cmp/cmp"
)

func TestTreesTakesAConjunctThatIsNoAtomAsOneLeafAndWarnsOfIt(t *testing.T) {
	// Setup
	c, err := glue.Start(gluetest.PythonGlue(t))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	bs, err := os.ReadFile("../../examples/csdfirbmc/printer_formal.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(bs))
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
	leaf := guardtree.Leaf()
	want := [][]guardtree.Tree{{leaf, leaf, leaf}, {leaf}, {leaf}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
	wantWarnings := []string{`conjunct 2 of the guard of edge "idle --> printing : 印刷?枚数 (../examples/csdfirbmc/printer_formal.puml:L14)" is not an atom: one leaf, not asked of the glue`}
	if diff := cmp.Diff(wantWarnings, warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}

func TestCheckGlue(t *testing.T) {
	testCases := map[string]struct {
		Glue gluelaunch.RenderingGlue
		Want error
	}{
		"the Go glue answers no boundaries": {
			Glue: gluelaunch.RenderingGlue{Go: true},
			Want: &guardtrees.NoBoundariesError{Language: "Go"},
		},
		"a glue command is left to Trees to ask": {
			Glue: gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{Evaluators: map[string]string{"python": "glue"}}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: none

			// Execute
			got := guardtrees.CheckGlue(tc.Glue)

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestTreesFromGlueRefusesAGlueItCannotAsk(t *testing.T) {
	testCases := map[string]struct {
		Glue             gluelaunch.RenderingGlue
		WantNoBoundaries bool
	}{
		"the Go glue, which answers no boundaries": {
			Glue:             gluelaunch.RenderingGlue{Go: true},
			WantNoBoundaries: true,
		},
		"a glue command that does not start": {
			Glue: gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{Evaluators: map[string]string{"python": "/nonexistent/glue"}}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{}

			// Execute
			_, _, err := guardtrees.TreesFromGlue(tc.Glue, func(string) string { return "" }, io.Discard, d)

			// Assert
			if err == nil {
				t.Fatal("want an error, got none")
			}
			var nb *guardtrees.NoBoundariesError
			if got := errors.As(err, &nb); got != tc.WantNoBoundaries {
				t.Errorf("*NoBoundariesError: want %v, got %v: %v", tc.WantNoBoundaries, got, err)
			}
		})
	}
}
