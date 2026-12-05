package gluecmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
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

func needPython(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
}

const hello = `{"op": "hello", "protocol": 3}` + "\n"

func TestThePythonGlueEvaluatesAnAtomWithItsDEFS(t *testing.T) {
	needPython(t)
	// Setup
	defs := filepath.Join(t.TempDir(), "defs.py")
	if err := os.WriteFile(defs, []byte("def step(n):\n    return n + 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	guard := `{"op": "guard", "atom": {"text": ["step(", ") == 2"], "holes": [0], "primed": [false]}, "values": [[1]]}` + "\n"

	// Exercise
	status, spy := run(t, csdfbmc.GluePython, map[string]string{"CSDF_CACHE": t.TempDir()}, hello+guard, defs)

	// Verify
	if status != 0 || !strings.HasSuffix(spy.Stdout.String(), `{"results": [true]}`+"\n") {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: t.TempDir removes the DEFS and the unpacked sources.
}

func TestDEFSRefusedAreExit2BeforeHello(t *testing.T) {
	needPython(t)
	broken := filepath.Join(t.TempDir(), "defs.py")
	if err := os.WriteFile(broken, []byte("STEP = undefined_name\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		glue csdfbmc.BundledGlue
		defs string
	}{
		"DEFS with an error to csdfglue-python": {csdfbmc.GluePython, broken},
		"any DEFS to csdfglue-ja":               {csdfbmc.GlueJa, "defs.txt"},
		"any DEFS to csdfglue-en":               {csdfbmc.GlueEn, "defs.txt"},
		"DEFS unread to csdfglue-isabelle":      {csdfbmc.GlueIsabelle, "/no/such/defs.thy"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := map[string]string{"CSDF_CACHE": t.TempDir()}

			// Exercise
			status, spy := run(t, c.glue, env, hello, c.defs)

			// Verify
			if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), c.defs) {
				t.Errorf("status = %d, stdout %q, stderr %q; want 2, nothing answered, and the DEFS named", status, spy.Stdout.String(), spy.Stderr.String())
			}

			// Teardown: t.TempDir removes the unpacked sources.
		})
	}
}

func TestAnUnknownOptionIsAUsageErrorWithExit1(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_CACHE": t.TempDir()}

	// Exercise
	status, spy := run(t, csdfbmc.GluePython, env, hello, "-bogus")

	// Verify
	if status != 1 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), "-bogus") {
		t.Errorf("status = %d, stdout %q, stderr %q; want 1 naming the option", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestAMissingInterpreterIsReportedWithExit2(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_CACHE": t.TempDir(), "CSDF_PYTHON": "/no/such/python3"}

	// Exercise
	status, spy := run(t, csdfbmc.GluePython, env, hello)

	// Verify
	if status != 2 || !strings.Contains(spy.Stderr.String(), "/no/such/python3") {
		t.Errorf("status = %d, stderr %q; want 2 naming the interpreter", status, spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestHelpSaysTheGluesDEFS(t *testing.T) {
	// Setup
	env := map[string]string{}

	// Exercise
	status, spy := run(t, csdfbmc.GlueJa, env, "", "-h")

	// Verify
	if status != 0 || !strings.Contains(spy.Stderr.String(), "Usage: csdfglue-ja") || !strings.Contains(spy.Stderr.String(), csdfbmc.GlueJa.Definitions) {
		t.Errorf("status = %d, stderr %q", status, spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestAProofGlueAnswersPreludeWithItsDEFSVerbatim(t *testing.T) {
	needPython(t)
	// Setup
	text := "definition Waste :: \"val \\<Rightarrow> bool\" where \"Waste v \\<equiv> True\"\n"
	defs := filepath.Join(t.TempDir(), "defs.thy")
	if err := os.WriteFile(defs, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	// Exercise
	status, spy := run(t, csdfbmc.GlueIsabelle, map[string]string{"CSDF_CACHE": t.TempDir()}, hello+`{"op": "prelude"}`+"\n", defs)

	// Verify
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	var answer struct{ Text string }
	if status != 0 || len(lines) != 2 || json.Unmarshal([]byte(lines[1]), &answer) != nil || answer.Text != text {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: t.TempDir removes the DEFS and the unpacked sources.
}
