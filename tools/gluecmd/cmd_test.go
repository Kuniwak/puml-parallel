package gluecmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func run(t *testing.T, g csdfbmc.BundledGlue, env map[string]string, stdin string, args ...string) (int, *cli.ProcInoutSpy) {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	status := tools.NewCommandFunc(NewParseOptionsFunc(g), NewMainFunc(g))(args, spy.New())
	return status, spy
}

func TestThePythonGlueEvaluatesAnAtomWithItsDEFS(t *testing.T) {
	// Setup
	pythontest.Require(t)
	defs := filepath.Join(t.TempDir(), "defs.py")
	if err := os.WriteFile(defs, []byte("def step(n):\n    return n + 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	guard := `{"op": "guard", "atom": {"text": ["step(", ") == 2"], "holes": [0], "primed": [false]}, "values": [[1]]}` + "\n"

	// Execute
	status, spy := run(t, csdfbmc.GluePython, map[string]string{"CSDF_CACHE": t.TempDir()}, gluetest.Hello+guard, defs)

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
		glue csdfbmc.BundledGlue
		defs string
	}{
		"DEFS with an error to csdfglue-python": {csdfbmc.GluePython, broken},
		"DEFS unread to csdfglue-isabelle":      {csdfbmc.GlueIsabelle, "/no/such/defs.thy"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)
			env := map[string]string{"CSDF_CACHE": t.TempDir()}

			// Execute
			status, spy := run(t, c.glue, env, gluetest.Hello, c.defs)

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
		glue       csdfbmc.BundledGlue
		stdin      string
		args       []string
		wantStatus int
		said       []string
	}{
		"an unknown option, a usage error": {glue: csdfbmc.GluePython, stdin: gluetest.Hello, args: []string{"-bogus"}, wantStatus: 1, said: []string{"-bogus"}},
		"-h, saying the glue's DEFS":       {glue: csdfbmc.GlueIsabelle, args: []string{"-h"}, said: []string{"Usage: csdfglue-isabelle", csdfbmc.GlueIsabelle.Definitions}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := map[string]string{"CSDF_CACHE": t.TempDir()}

			// Execute
			status, spy := run(t, tt.glue, env, tt.stdin, tt.args...)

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

func TestAMissingInterpreterIsReportedWithExit2(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_CACHE": t.TempDir(), "CSDF_PYTHON": "/no/such/python3"}

	// Execute
	status, spy := run(t, csdfbmc.GluePython, env, gluetest.Hello)

	// Assert
	if status != 2 || !strings.Contains(spy.Stderr.String(), "/no/such/python3") {
		t.Errorf("status = %d, stderr %q; want 2 naming the interpreter", status, spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestAProofGlueAnswersPreludeWithItsDEFSVerbatim(t *testing.T) {
	// Setup
	pythontest.Require(t)
	text := "definition Waste :: \"val \\<Rightarrow> bool\" where \"Waste v \\<equiv> True\"\n"
	defs := filepath.Join(t.TempDir(), "defs.thy")
	if err := os.WriteFile(defs, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := run(t, csdfbmc.GlueIsabelle, map[string]string{"CSDF_CACHE": t.TempDir()}, gluetest.Hello+`{"op": "prelude"}`+"\n", defs)

	// Assert
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	var answer struct{ Text string }
	if status != 0 || len(lines) != 2 || json.Unmarshal([]byte(lines[1]), &answer) != nil || answer.Text != text {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: t.TempDir removes the DEFS and the unpacked sources.
}
