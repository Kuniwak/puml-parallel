package gluecmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
)

func TestThePythonGlueEvaluatesAnAtomWithItsDEFS(t *testing.T) {
	// Setup
	pythontest.Require(t)
	defs := filepath.Join(t.TempDir(), "defs.py")
	if err := os.WriteFile(defs, []byte("def step(n):\n    return n + 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	guard := `{"op": "guard", "atom": {"text": ["step(", ") == 2"], "holes": [0], "primed": [false]}, "values": [[1]]}` + "\n"

	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(gluelaunch.GluePython), map[string]string{"CSDF_CACHE": t.TempDir()}, gluetest.Hello+guard, defs)

	// Assert
	if status != 0 || !strings.HasSuffix(spy.Stdout.String(), `{"results": [true]}`+"\n") {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: t.TempDir removes the DEFS and the unpacked sources.
}

func TestDEFSRefusedAreExit2BeforeHello(t *testing.T) {
	// Setup
	broken := filepath.Join(t.TempDir(), "defs.py")
	if err := os.WriteFile(broken, []byte("STEP = undefined_name\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		glue gluelaunch.BundledGlue
		defs string
	}{
		"DEFS with an error to csdfglue-python": {gluelaunch.GluePython, broken},
		"DEFS unread to csdfglue-python":        {gluelaunch.GluePython, "/no/such/defs.py"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)
			env := map[string]string{"CSDF_CACHE": t.TempDir()}

			// Execute
			status, spy := cli.RunSpied(t.Context(), NewCommandFunc(c.glue), env, gluetest.Hello, c.defs)

			// Assert
			if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), c.defs) {
				t.Errorf("status = %d, stdout %q, stderr %q; want 2, nothing answered, and the DEFS named", status, spy.Stdout.String(), spy.Stderr.String())
			}

			// Teardown: t.TempDir removes the unpacked sources.
		})
	}
}

// What a glue says on standard error of its options, answering nothing.
func TestTheGlueSaysOfItsOptions(t *testing.T) {
	tests := map[string]struct {
		glue       gluelaunch.BundledGlue
		stdin      string
		args       []string
		wantStatus int
		said       []string
	}{
		"an unknown option, a usage error": {glue: gluelaunch.GluePython, stdin: gluetest.Hello, args: []string{"-bogus"}, wantStatus: 1, said: []string{"-bogus"}},
		"-h, saying the glue's DEFS":       {glue: gluelaunch.GluePython, args: []string{"-h"}, said: []string{"Usage: csdfglue-python", gluelaunch.GluePython.Definitions}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := map[string]string{"CSDF_CACHE": t.TempDir()}

			// Execute
			status, spy := cli.RunSpied(t.Context(), NewCommandFunc(tt.glue), env, tt.stdin, tt.args...)

			// Assert
			if status != tt.wantStatus || spy.Stdout.String() != "" {
				t.Errorf("status = %d, stdout %q; want %d and nothing answered", status, spy.Stdout.String(), tt.wantStatus)
			}
			for _, word := range tt.said {
				if !strings.Contains(spy.Stderr.String(), word) {
					t.Errorf("stderr %q; want %q said", spy.Stderr.String(), word)
				}
			}

			// Teardown: t.TempDir removes the cache.
		})
	}
}

// The interpreter is the glue's own argument, --python: one it cannot find
// is reported with exit 2, naming it.
func TestAMissingInterpreterIsReportedWithExit2(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_CACHE": t.TempDir()}

	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(gluelaunch.GluePython), env, gluetest.Hello, "--python", "/no/such/python3")

	// Assert
	if status != 2 || !strings.Contains(spy.Stderr.String(), "/no/such/python3") {
		t.Errorf("status = %d, stderr %q; want 2 naming the interpreter", status, spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestThePythonGlueNamesItsConvention(t *testing.T) {
	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(gluelaunch.GluePython), map[string]string{}, "", "--convention")

	// Assert
	if status != 0 || spy.Stdout.String() != "csdf-defs.py\n" {
		t.Errorf("status = %d, stdout %q", status, spy.Stdout.String())
	}

	// Teardown: nothing to undo.
}

// No environment variable chooses the interpreter: a $CSDF_PYTHON is not
// read, so that it never seems to act on a glue given otherwise.
func TestTheInterpreterIsNotChosenByTheEnvironment(t *testing.T) {
	// Setup
	pythontest.Require(t)
	env := map[string]string{"CSDF_CACHE": t.TempDir(), "CSDF_PYTHON": "/no/such/python3"}

	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(gluelaunch.GluePython), env, gluetest.Hello)

	// Assert
	if status != 0 || strings.Contains(spy.Stderr.String(), "/no/such/python3") {
		t.Errorf("status = %d, stderr %q; want the glue run by python3", status, spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}
