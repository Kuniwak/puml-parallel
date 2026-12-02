package csdfbmccmd

import (
	"os"
	"os/exec"
	"path/filepath"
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

func TestGoWalksADiagramWrittenWithMarkersAsItsBuiltins(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the PATH")
	}
	ex := "../../../examples/bmc/printer_retry_go/"
	markers := "../../../examples/bmc/markers/"
	status, spy := run(t, map[string]string{"CSDFBMC_CACHE": t.TempDir()},
		"go", "-source", markers+"printer_retry_go.puml", markers+"printer_retry_go.json", ex+"defs", ex+"module", "--max-states", "100000")
	if status != 1 {
		t.Fatalf("status = %d, want 1 (a deadlock found)\nstderr: %s", status, spy.Stderr.String())
	}
	if out := spy.Stdout.String(); !strings.HasPrefix(out, "states: 2616\n") {
		t.Errorf("stdout: %s", out)
	}
}

func TestGoRefusesADiagramOfAnotherLanguageBeforeItBuilds(t *testing.T) {
	ex := "../../../examples/bmc/printer_retry_go/"
	status, spy := run(t, map[string]string{"CSDFBMC_CACHE": t.TempDir()},
		"go", "../../../examples/bmc/markers/printer_formal.json", ex+"defs", ex+"module")
	if status != 2 || !strings.Contains(spy.Stderr.String(), "records the language python 1") {
		t.Errorf("status = %d, stderr %q; want 2 and the language", status, spy.Stderr.String())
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

func TestGoRefusesAnInputFunctionBeforeBuilding(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the PATH")
	}
	// Setup
	path := filepath.Join(t.TempDir(), "d.json")
	if err := os.WriteFile(path, []byte(`{"version":3,"name":"D","states":["a"],"labels":{},"vars":{"a":[{"name":"n","type":"N"}]},"channels":{"start":["Job"]},"init":"a","init_post":[],"init_line":3,"edges":[{"src":"a","dst":"a","channel":"start","fields":[{"dir":"?","name":"job"}],"label":"start?job","guard":[{"kind":"builtin","op":"inputs","function":"Jobs","inputs":1,"args":[{"kind":"free","name":"n"},{"kind":"free","name":"job"}]}],"post":[],"line":7}],"ends":[],"assumes":[],"families":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := run(t, map[string]string{"CSDFBMC_CACHE": t.TempDir()}, "go", path, "defs", "module")

	// Assert
	want := "a --> a : start?job (line 7): the input function Jobs is not supported by the Go walk yet"
	if status != 2 || !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("status = %d, stderr %q; want 2 and %q", status, spy.Stderr.String(), want)
	}
}
