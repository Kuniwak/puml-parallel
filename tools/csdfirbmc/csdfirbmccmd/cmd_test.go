package csdfirbmccmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/pipetest"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// command is csdfirbmc's command.
func command() cli.CommandFunc { return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()) }

func TestVersionAndHelpAreTheLaunchersOwn(t *testing.T) {
	status, spy := cli.RunSpied(t.Context(), command(), nil, "", "-v")
	if status != 0 || spy.Stdout.String() != version.Version+"\n" {
		t.Errorf("-v: status %d, stdout %q", status, spy.Stdout.String())
	}
	status, spy = cli.RunSpied(t.Context(), command(), nil, "", "-h")
	if status != 0 || !strings.Contains(spy.Stderr.String(), "Usage: csdfirbmc") {
		t.Errorf("-h: status %d, stderr %q", status, spy.Stderr.String())
	}
}

func TestEverythingAfterTheLaunchersOptionsGoesToTheChecker(t *testing.T) {
	// Setup
	pythontest.Require(t)
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir()}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), env, "",
		"../../../examples/csdfirbmc/printer_formal.json", "../../../examples/csdfirbmc/printer_formal_defs.py",
		"--evaluator-module", "csdfbmc.python_glue ../../../examples/csdfirbmc/printer_formal_defs.py", "--json")

	// Assert
	if status != 1 {
		t.Fatalf("status = %d, want 1 (a deadlock found)\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.Contains(out, `"deadlocks"`) {
		t.Errorf("--json was not passed through; stdout: %s", out)
	}
	if spy.Stderr.Len() != 0 {
		t.Errorf("want nothing on stderr, got %q", spy.Stderr.String())
	}
}

func TestADiagramWrittenInANaturalLanguageIsRefusedByAnEvaluationGlue(t *testing.T) {
	// Setup
	pythontest.Require(t)
	members := "../../../examples/csdfpromote/MEMBERS.puml"
	expanded := pipetest.ExpandedJSON(t, members, "", "-evaluator", "ja="+gluetest.Built(t, "csdfglue-ja"))
	diagram := filepath.Join(t.TempDir(), "members.json")
	if err := os.WriteFile(diagram, []byte(expanded), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "",
		diagram, "../../../examples/csdfirbmc/printer_formal_defs.py", "--evaluator-module", "csdfbmc.python_glue")

	// Assert
	if status != 2 || !strings.Contains(spy.Stderr.String(), "records the language ja 2, but the glue reads python") {
		t.Errorf("status = %d, stderr %q; want 2 and the languages", status, spy.Stderr.String())
	}
}

func TestTheCheckersUsageErrorIsItsExitStatus(t *testing.T) {
	// Setup
	pythontest.Require(t)
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir()}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), env, "", "no-such-diagram.json", "no-such-checks.py")

	// Assert
	if status != 2 || !strings.Contains(spy.Stderr.String(), "csdfirbmc:") {
		t.Errorf("status = %d, stderr %q; want 2 and the checker's own message", status, spy.Stderr.String())
	}
}

func TestAMissingInterpreterIsReported(t *testing.T) {
	status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "", "-python", "/no/such/python3", "a.json", "b.py")
	if status != 2 || !strings.Contains(spy.Stderr.String(), "/no/such/python3") {
		t.Errorf("status = %d, stderr %q; want 2 naming the interpreter", status, spy.Stderr.String())
	}
}

func TestNextRunsTheValuePromptModule(t *testing.T) {
	// Setup
	pythontest.Require(t)
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir()}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), env, "",
		"next", "../../../examples/csdfirbmc/printer_formal.json", "../../../examples/csdfirbmc/printer_formal_defs.py",
		"--evaluator-module", "csdfbmc.python_glue ../../../examples/csdfirbmc/printer_formal_defs.py", "--initial")

	// Assert
	if status != 0 {
		t.Fatalf("status = %d, stderr %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.Contains(out, `"candidates"`) || !strings.Contains(out, `"values": [3]`) {
		t.Errorf("next --initial printed %q", out)
	}
}

func TestShapesRunsTheShapesModule(t *testing.T) {
	// Setup
	pythontest.Require(t)
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir()}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), env, "",
		"shapes", "../../../examples/csdfirbmc/printer_formal.json")

	// Assert
	if status != 0 {
		t.Fatalf("status = %d, stderr %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.Contains(out, `"vars"`) || !strings.Contains(out, `"印刷枚数": "Nat"`) {
		t.Errorf("shapes printed %q", out)
	}
}

func TestShapesTakesTheTypesOfAChecksModule(t *testing.T) {
	// Setup
	pythontest.Require(t)
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir()}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), env, "",
		"shapes", "../../../examples/csdfirbmc/printer_formal.json", "../../../examples/csdfirbmc/printer_formal_defs.py")

	// Assert
	if status != 0 {
		t.Fatalf("status = %d, stderr %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.Contains(out, `"values"`) {
		t.Errorf("shapes printed %q", out)
	}
}

func TestAnInputFunctionReadingTheViewsOfInstancesIsAnsweredThroughCsdfglueGo(t *testing.T) {
	// Setup
	pythontest.Require(t)
	goGlue := gluetest.Built(t, "csdfglue-go")
	dir := "../../../csdf/bmc/conformance/testdata/candidates"
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir()}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), env, "",
		filepath.Join(dir, "diagram.json"), filepath.Join(dir, "checks.json"),
		"--evaluator", "go="+protocol.ShellQuote(goGlue)+" "+protocol.ShellQuote(filepath.Join(dir, "go", "defs.go"))+" "+protocol.ShellQuote(filepath.Join(dir, "go", "types.go")), "--json")

	// Assert
	if status != 0 || !strings.Contains(spy.Stdout.String(), `"states": 816`) {
		t.Errorf("status = %d, want 0 and 816 states (#519)\nstdout: %s\nstderr: %s", status, spy.Stdout.String(), spy.Stderr.String())
	}
}
