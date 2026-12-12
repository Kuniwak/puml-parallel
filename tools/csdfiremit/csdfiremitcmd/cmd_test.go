package csdfiremitcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/internal/gobuild"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

const (
	// diagram records the language go, as csdfpromote -format json writes it.
	diagram    = "../../../csdf/bmc/conformance/testdata/sampled/diagram.json"
	checksData = "../../../csdf/bmc/conformance/testdata/sampled/checks.json"
	report     = "../../../csdf/bmc/conformance/testdata/sampled/report.json"
	// types are the DEFS giving the types checksData names.
	types = "../../../csdf/bmc/conformance/testdata/sampled/go/types.go"
	// unrecorded records no language.
	unrecorded = "testdata/unrecorded.json"
)

// glueOf is the -evaluator LANG=CMD of the test glue of language, providing
// emit.
func glueOf(language string) string { return language + "=sh testdata/emitglue.sh " + language }

func TestMainWritesTheFilesTheGlueOfTheDiagramsLanguageEmits(t *testing.T) {
	tests := map[string]struct{ diagram string }{
		"a diagram recording the glue's language": {diagram: diagram},
		"a diagram recording no language":         {diagram: unrecorded},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			out := filepath.Join(t.TempDir(), "model")

			// Execute
			status, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", glueOf("go"), "-o", out, tc.diagram, checksData)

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
		})
	}
}

func TestMainWritesAModelOfCsdfglueGoThatGoBuildsAndThatReportsAsExpected(t *testing.T) {
	// Setup
	glue := gluetest.Built(t, "csdfglue-go")
	want, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "model")

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", "go="+glue+" "+types, "-o", out, diagram, checksData)

	// Verify
	if status != 0 {
		t.Fatalf("status = %d; stderr %q", status, spy.Stderr.String())
	}
	if err := gobuild.Build(out, ".", "check"); err != nil {
		t.Fatalf("the files written: %v", err)
	}
	got, err := exec.Command(filepath.Join(out, "check")).Output()
	if err != nil || string(got) != string(want) {
		t.Errorf("the model reported %v\n%s\nwant\n%s", err, got, want)
	}
}

// A usage error exits 1, as every tool's does; what it cannot emit, 2.
func TestMainRefusesWhatItCannotEmit(t *testing.T) {
	// Setup
	full, file := t.TempDir(), filepath.Join(t.TempDir(), "file")
	for _, p := range []string{filepath.Join(full, "kept"), file} {
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(t.TempDir(), "model")
	refused := filepath.Join(t.TempDir(), "model")
	tests := map[string]struct {
		args   []string
		status int
		want   string
	}{
		"no glue, none on the PATH":                            {args: []string{"-o", out, diagram, checksData}, status: 2, want: "csdfglue-go"},
		"a glue by a Python module":                            {args: []string{"-evaluator-module", "m", "-o", out, diagram, checksData}, status: 1, want: "-evaluator-module"},
		"no directory":                                         {args: []string{"-evaluator", glueOf("go"), diagram, checksData}, status: 1, want: "-o"},
		"no checks data":                                       {args: []string{"-evaluator", glueOf("go"), "-o", out, diagram}, status: 1, want: "DIAGRAM CHECKS"},
		"a directory not empty":                                {args: []string{"-evaluator", glueOf("go"), "-o", full, diagram, checksData}, status: 2, want: "not empty"},
		"a file, not a directory":                              {args: []string{"-evaluator", glueOf("go"), "-o", file, diagram, checksData}, status: 2, want: "give a directory new or empty"},
		"a glue of another language":                           {args: []string{"-evaluator", glueOf("python"), "-o", out, diagram, checksData}, status: 2, want: "Error: the diagram records the language go, but the glue given reads python\n"},
		"a glue not providing emit":                            {args: []string{"-evaluator", glueOf("go") + ` '"evaluation"'`, "-o", out, diagram, checksData}, status: 2, want: "Error: protocol.Client.Emit: the go glue does not provide emit\n"},
		"a diagram holding a clause but recording no language": {args: []string{"-evaluator", glueOf("go"), "-o", refused, "testdata/nolanguage.json", checksData}, status: 2, want: "the diagram holds a clause but records no language"},
		"checks data malformed":                                {args: []string{"-evaluator", glueOf("go"), "-o", out, diagram, diagram}, status: 2, want: "csdf-checks"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := cli.RunSpied(t.Context(), command(), nil, "", tc.args...)

			// Verify
			if status != tc.status || !strings.Contains(spy.Stderr.String(), tc.want) {
				t.Errorf("status %d, stderr %q; want %d and %q", status, spy.Stderr.String(), tc.status, tc.want)
			}
		})
	}
}

func TestMainNamesTheFileOfTheConventionToTheGlueAsDEFS(t *testing.T) {
	// Setup
	emitglue, diagramPath, checksPath := gluetest.Abs(t, "testdata/emitglue.sh"), gluetest.Abs(t, diagram), gluetest.Abs(t, checksData)
	bin := t.TempDir()
	path := gluetest.ConventionGlue(t, bin, "csdfglue-go", "echo csdf-defs.go; exit 0", `exec sh "`+emitglue+`" go`)
	gluetest.InWorkDir(t, "csdf-defs.go")

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", "go="+path, "-o", filepath.Join(t.TempDir(), "model"), diagramPath, checksPath)

	// Assert
	args, started := gluetest.Started(bin, "csdfglue-go")
	want := "csdfiremit: DEFS: ./csdf-defs.go (the file of csdfglue-go's convention)\n"
	if status != 0 || !started || args != "./csdf-defs.go" || !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("status = %d, glue's arguments %q, stderr %q; want ./csdf-defs.go, saying %q", status, args, spy.Stderr.String(), want)
	}

	// Teardown: t.TempDir and t.Chdir undo what Setup made.
}

// command is the command under test.
func command() cli.CommandFunc { return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()) }
