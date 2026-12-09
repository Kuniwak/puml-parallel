package csdfirbmccmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers/gomarkerstest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

func TestGoWalksADiagramBindingByAnExistsMarker(t *testing.T) {
	gluetest.RequireGo(t)
	// Setup: HIDDEN.json in the Go glue, written with its markers, as
	// csdfpromote -evaluator-go -format json writes a bound of ∃.
	path, td := markedHiddenDiagram(t)

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), buildEnv(t), "", "go", path, td+"defs", td+"checks.json")

	// Assert
	if status != 1 {
		t.Fatalf("status = %d, want 1 (a deadlock found)\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.HasPrefix(out, "states: 4\n") {
		t.Errorf("stdout: %s", out)
	}
}

func TestGoCompilesTheGoGlueAndWalksWithIt(t *testing.T) {
	gluetest.RequireGo(t)
	ex := "../../../examples/csdfirbmc/printer_retry_go/"
	status, spy := cli.RunSpied(t.Context(), command(), buildEnv(t), "",
		"go", "-source", ex+"printer_retry_go.puml", ex+"printer_retry_go.json", ex+"defs", ex+"checks.json", "--max-states", "100000")
	if status != 1 {
		t.Fatalf("status = %d, want 1 (a deadlock found)\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.HasPrefix(out, "states: 2830\n") {
		t.Errorf("stdout: %s", out)
	}
}

func TestGoWalksADiagramWrittenWithMarkersAsItsBuiltins(t *testing.T) {
	gluetest.RequireGo(t)
	ex := "../../../examples/csdfirbmc/printer_retry_go/"
	status, spy := cli.RunSpied(t.Context(), command(), buildEnv(t), "",
		"go", "-source", ex+"printer_retry_go.puml", ex+"printer_retry_go.json", ex+"defs", ex+"checks.json", "--max-states", "100000")
	if status != 1 {
		t.Fatalf("status = %d, want 1 (a deadlock found)\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.HasPrefix(out, "states: 2830\n") {
		t.Errorf("stdout: %s", out)
	}
}

func TestGoRefusesADiagramOfAnotherLanguageBeforeItBuilds(t *testing.T) {
	ex := "../../../examples/csdfirbmc/printer_retry_go/"
	status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "",
		"go", "../../../examples/csdfirbmc/printer_formal.json", ex+"defs", ex+"checks.json")
	if status != 2 || !strings.Contains(spy.Stderr.String(), "records the language python 2") {
		t.Errorf("status = %d, stderr %q; want 2 and the language", status, spy.Stderr.String())
	}
}

func TestGoNextAnswersWhatTheClausesAdmitAtAValuePrompt(t *testing.T) {
	gluetest.RequireGo(t)
	ex := "../../../examples/csdfirbmc/printer_retry_go/"
	status, spy := cli.RunSpied(t.Context(), command(), buildEnv(t), "",
		"go", "-source", ex+"printer_retry_go.puml", "next", ex+"printer_retry_go.json", ex+"defs", ex+"checks.json", "--initial")
	if status != 0 {
		t.Fatalf("status = %d, want 0\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); out != `{"candidates": [{"params": {}, "values": [4, 0, 0]}]}`+"\n" {
		t.Errorf("stdout: %s", out)
	}
}

func TestGoNeedsTheDiagramTheDefinitionsAndTheChecksModule(t *testing.T) {
	status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "", "go", "a.json", "defs")
	if status != 2 || !strings.Contains(spy.Stderr.String(), "<checks.json>") {
		t.Errorf("status = %d, stderr %q; want 2 and the usage", status, spy.Stderr.String())
	}
}

func TestGoNextNeedsTheDiagramTheDefinitionsAndTheChecksModule(t *testing.T) {
	status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "", "go", "next", "a.json", "defs")
	if status != 2 || !strings.Contains(spy.Stderr.String(), "<checks.json>") {
		t.Errorf("status = %d, stderr %q; want 2 and the usage", status, spy.Stderr.String())
	}
}

func TestGoBuildsWithTheGoCommandNamedByTheOptionOrCSDFBMC_GO(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		args []string
	}{
		{"-go", map[string]string{}, []string{"go", "-go", "/no/such/go", "a.json", "defs", "module"}},
		{"$CSDFBMC_GO", map[string]string{"CSDFBMC_GO": "/no/such/go"}, []string{"go", "a.json", "defs", "module"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			c.env["CSDFBMC_CACHE"] = t.TempDir()

			// Execute
			status, spy := cli.RunSpied(t.Context(), command(), c.env, "", c.args...)

			// Assert
			if status != 2 || !strings.Contains(spy.Stderr.String(), "/no/such/go") {
				t.Errorf("status = %d, stderr %q; want 2 and the go command named", status, spy.Stderr.String())
			}
		})
	}
}

func TestGoRefusesAnInputFunctionOfTwoNumbersOfInputsBeforeBuilding(t *testing.T) {
	gluetest.RequireGo(t)
	// Setup: Jobs is given n from a, and n and m from b.
	path := filepath.Join(t.TempDir(), "d.json")
	diagram := coretest.TwoArities(t, "n", "m")
	if err := os.WriteFile(path, diagram, 0o600); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "", "go", "-source", "d.puml", path, "defs", "module")

	// Assert
	want := "d.puml:8: the input function Jobs is given 2 inputs, and 1 at d.puml:7; a Go function takes one number of arguments"
	if status != 2 || !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("status = %d, stderr %q; want 2 and %q", status, spy.Stderr.String(), want)
	}
}

func TestGoBuildsInTheEnvironmentOfTheTool(t *testing.T) {
	// Setup: a go command that records $MARK and fails.
	goCmd, recorded := gluetest.EnvRecordingGo(t, "MARK")
	path, td := markedHiddenDiagram(t)
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir(), "MARK": "of the tool"}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), env, "", "go", "-go", goCmd, path, td+"defs", td+"checks.json")

	// Assert
	mark, err := recorded()
	if status != 2 || err != nil || mark != "of the tool" {
		t.Errorf("status = %d, $MARK %q (%v); want 2 and %q\nstderr: %s", status, mark, err, "of the tool", spy.Stderr.String())
	}
}

// buildEnv is the environment of the test, which a build of the go
// command needs, the cache of the executables a directory of the test's.
func buildEnv(t *testing.T) map[string]string {
	env := cli.EnvMapOf(os.Environ())
	env["CSDFBMC_CACHE"] = t.TempDir()
	return env
}

// markedHiddenDiagram is the path of HIDDEN.json in the Go glue, written
// with its markers, as csdfpromote -evaluator-go -format json writes a
// bound of ∃, and td the directory of its definitions and checks data.
func markedHiddenDiagram(t *testing.T) (path, td string) {
	t.Helper()
	td = "../../../csdf/bmc/compile/testdata/hidden/"
	data, err := os.ReadFile(td + "HIDDEN.json")
	if err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(t.TempDir(), "d.json")
	if err := os.WriteFile(path, gomarkerstest.Marked(t, data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, td
}
