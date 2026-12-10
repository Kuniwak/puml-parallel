package bmc_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestCheckerArgsOfNext(t *testing.T) {
	type testCase struct {
		Checker bmc.Checker
		Want    []string
	}

	testCases := map[string]testCase{
		"a checks module and a glue module": {
			Checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue defs.py"},
			Want:    []string{"next", "d.json", "c.py", "--evaluator-module", "csdfbmc.python_glue defs.py"},
		},
		"a glue module run by an interpreter, named before next": {
			Checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue", Python: "python3.12"},
			Want:    []string{"-python", "python3.12", "next", "d.json", "c.py", "--evaluator-module", "csdfbmc.python_glue"},
		},
		"glues by language, in the order of their languages": {
			Checker: bmc.Checker{Checks: "c.py", Evaluators: map[string]string{"python": "csdfglue-python defs.py", "go": "csdfglue-go"}},
			Want:    []string{"next", "d.json", "c.py", "--evaluator", "go=csdfglue-go", "--evaluator", "python=csdfglue-python defs.py"},
		},
		"no glue, csdfirbmc taking the default of the diagram's language": {
			Checker: bmc.Checker{Checks: "c.py"},
			Want:    []string{"next", "d.json", "c.py"},
		},
		"the Go glue, whose executable holds its checks module and glue": {
			Checker: bmc.Checker{GoModule: "module"},
			Want:    []string{"next", "d.json"},
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			checker := testCase.Checker

			// Execute
			got := checker.NextArgs("d.json")

			// Assert
			if diff := cmp.Diff(testCase.Want, got); diff != "" {
				t.Errorf("NextArgs() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCheckerOfTheGoGlueAsks(t *testing.T) {
	// Setup
	checker := bmc.Checker{GoModule: "module"}

	// Execute
	asks := checker.Asks()

	// Assert
	if !asks {
		t.Error("a checker of the Go glue does not ask")
	}
}

func TestForDiagramWritesTheDiagramAsCsdfparsePrintsIt(t *testing.T) {
	// Setup
	src := []byte("@startuml\nstate \"S\" as s0\ns0 : n ; n\n[*] --> s0 : @eq(n', 0)\n' CSDF-POST-MODE predicate\n@enduml\n")

	// Execute
	s, cleanup, err := forSource(t, src, bmc.Checker{}, bmc.RunCsdfbmc)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	raw, err := os.ReadFile(s.Diagram())
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if d.Init != "s0" || len(d.Vars["s0"]) != 1 {
		t.Errorf("the diagram read back = %+v, want s0 holding n", d)
	}
}

func forSource(t *testing.T, src []byte, checker bmc.Checker, run bmc.Runner) (*bmc.Suggester, func(), error) {
	t.Helper()
	d, err := step2test.ReadBytes("test.puml", bytes.NewReader(src), coreio.NoLift)
	if err != nil {
		t.Fatalf("Setup: step2test.ReadBytes(, coreio.NoLift) error = %v", err)
	}
	return bmc.ForDiagram(d, checker, run)
}
