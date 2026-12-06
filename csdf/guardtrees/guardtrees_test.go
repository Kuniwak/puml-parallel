package guardtrees_test

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtrees"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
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

func TestCheckGlue(t *testing.T) {
	testCases := map[string]struct {
		Glue csdfbmc.RenderingGlue
		Want error
	}{
		"the Go glue answers no boundaries": {
			Glue: csdfbmc.RenderingGlue{Go: true},
			Want: &guardtrees.NoBoundariesError{Language: "Go"},
		},
		"a glue command is left to Trees to ask": {
			Glue: csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{Evaluator: "glue"}},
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
		Glue             csdfbmc.RenderingGlue
		WantNoBoundaries bool
	}{
		"the Go glue, which answers no boundaries": {
			Glue:             csdfbmc.RenderingGlue{Go: true},
			WantNoBoundaries: true,
		},
		"a glue command that does not start": {
			Glue: csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{Evaluator: "/nonexistent/glue"}},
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
