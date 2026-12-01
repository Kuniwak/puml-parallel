package csdfbmccmd

import (
	"os/exec"
	"strings"
	"testing"
)

func TestGoCompilesTheGoGlueAndWalksWithIt(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the PATH")
	}
	ex := "../../../examples/bmc/printer_retry_go/"
	status, spy := run(t, map[string]string{"CSDFBMC_CACHE": t.TempDir()},
		"go", "-source", ex+"printer_retry_go.puml", ex+"printer_retry_go.json", ex+"defs", ex+"module", "--max-states", "100000")
	if status != 1 {
		t.Fatalf("status = %d, want 1 (a deadlock found)\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.HasPrefix(out, "states: 2616\n") {
		t.Errorf("stdout: %s", out)
	}
}

func TestGoNextAnswersWhatTheClausesAdmitAtAValuePrompt(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the PATH")
	}
	ex := "../../../examples/bmc/printer_retry_go/"
	status, spy := run(t, map[string]string{"CSDFBMC_CACHE": t.TempDir()},
		"go", "-source", ex+"printer_retry_go.puml", "next", ex+"printer_retry_go.json", ex+"defs", ex+"module", "--initial")
	if status != 0 {
		t.Fatalf("status = %d, want 0\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); out != `{"candidates": [{"params": {}, "values": [4, 0, 0]}]}`+"\n" {
		t.Errorf("stdout: %s", out)
	}
}

func TestGoNeedsTheDiagramTheDefinitionsAndTheChecksModule(t *testing.T) {
	status, spy := run(t, map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "go", "a.json", "defs")
	if status != 2 || !strings.Contains(spy.Stderr.String(), "<module-dir>") {
		t.Errorf("status = %d, stderr %q; want 2 and the usage", status, spy.Stderr.String())
	}
}

func TestGoNextNeedsTheDiagramTheDefinitionsAndTheChecksModule(t *testing.T) {
	status, spy := run(t, map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "go", "next", "a.json", "defs")
	if status != 2 || !strings.Contains(spy.Stderr.String(), "<module-dir>") {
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
			status, spy := run(t, c.env, c.args...)

			// Assert
			if status != 2 || !strings.Contains(spy.Stderr.String(), "/no/such/go") {
				t.Errorf("status = %d, stderr %q; want 2 and the go command named", status, spy.Stderr.String())
			}
		})
	}
}
