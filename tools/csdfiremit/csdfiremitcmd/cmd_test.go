package csdfiremitcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

const (
	// diagram records the language go, as csdfpromote -format json writes it.
	diagram = "../../../csdf/bmc/conformance/testdata/sampled/diagram.json"
	checks  = "../../../csdf/bmc/conformance/testdata/sampled/checks.json"
)

// glueOf is the command line of the test glue of language.
func glueOf(language string) string { return "sh testdata/emitglue.sh " + language }

func run(args ...string) (int, *cli.ProcInoutSpy) {
	spy := cli.SpyProcInout()
	status := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New())
	return status, spy
}

func TestMainWritesTheFilesTheGlueOfTheDiagramsLanguageEmits(t *testing.T) {
	// Setup
	out := filepath.Join(t.TempDir(), "model")

	// Execute
	status, spy := run("-evaluator", glueOf("go"), "-o", out, diagram, checks)

	// Verify
	if status != 0 {
		t.Fatalf("status = %d; stderr %q", status, spy.Stderr.String())
	}
	for p, want := range map[string]string{"go.mod": "module csdfgo\n", "defs/defs.go": "package defs\n"} {
		got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(p)))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", p, got, err, want)
		}
	}
}

func TestMainWritesAModelOfCsdfglueGoThatGoBuildsAndThatReportsAsExpected(t *testing.T) {
	// Setup
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	bin := t.TempDir()
	if out, err := exec.Command(goCmd, "build", "-o", bin, "../../csdfglue-go").CombinedOutput(); err != nil {
		t.Fatalf("go build csdfglue-go: %v\n%s", err, out)
	}
	want, err := os.ReadFile("../../../csdf/bmc/conformance/testdata/sampled/report.json")
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "model")

	// Execute
	status, spy := run("-evaluator", filepath.Join(bin, "csdfglue-go"), "-o", out, diagram, checks)
	if status != 0 {
		t.Fatalf("status = %d; stderr %q", status, spy.Stderr.String())
	}
	build := exec.Command(goCmd, "build", "-o", "check", ".")
	build.Dir = out
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	got, err := exec.Command(filepath.Join(out, "check")).Output()

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("the model reported\n%s\nwant\n%s", got, want)
	}
}

// A usage error exits 1, as every tool's does; what it cannot emit, 2.
func TestMainRefusesWhatItCannotEmit(t *testing.T) {
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "kept"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	unrecorded := filepath.Join(t.TempDir(), "d.json")
	if err := os.WriteFile(unrecorded, []byte(`{"version": 3, "name": "d", "states": ["a"], "labels": {}, "vars": {"a": []}, "channels": {}, "init": "a", "init_post": [], "init_line": 1, "edges": [], "ends": [], "assumes": [], "families": []}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := func() string { return filepath.Join(t.TempDir(), "model") }
	tests := map[string]struct {
		args   []string
		status int
		want   string
	}{
		"no glue":                    {args: []string{"-o", out(), diagram, checks}, status: 1, want: "-evaluator"},
		"no directory":               {args: []string{"-evaluator", glueOf("go"), diagram, checks}, status: 1, want: "-o"},
		"no checks data":             {args: []string{"-evaluator", glueOf("go"), "-o", out(), diagram}, status: 1, want: "DIAGRAM CHECKS"},
		"a directory not empty":      {args: []string{"-evaluator", glueOf("go"), "-o", full, diagram, checks}, status: 2, want: "not empty"},
		"a glue of another language": {args: []string{"-evaluator", glueOf("python"), "-o", out(), diagram, checks}, status: 2, want: "the glue reads python, not go, the diagram's language"},
		"a diagram of no language":   {args: []string{"-evaluator", glueOf("go"), "-o", out(), unrecorded, checks}, status: 2, want: "records no language"},
		"checks data malformed":      {args: []string{"-evaluator", glueOf("go"), "-o", out(), diagram, diagram}, status: 2, want: "csdf-checks"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := run(tc.args...)

			// Verify
			if status != tc.status || !strings.Contains(spy.Stderr.String(), tc.want) {
				t.Errorf("status %d, stderr %q; want %d and %q", status, spy.Stderr.String(), tc.status, tc.want)
			}
		})
	}
}
