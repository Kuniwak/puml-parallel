package compile

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmitWritesAModuleThatBuildsOutsideTheCheckerAndReportsAsCsdfirbmcGo(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	in := inputs(t, exampleDiagram, "")
	checks, err := os.ReadFile(in.Module)
	if err != nil {
		t.Fatal(err)
	}
	want := reported(t, ".", exampleExecutable(t), exampleDiagram, "--json", "--max-states", "300")
	dir := t.TempDir()

	// Execute
	files, err := b.Emit(t.Context(), EmitInputs{Diagram: in.Diagram, Defs: []string{filepath.Join(example, "defs", "defs.go")}, Checks: checks})
	if err != nil {
		t.Fatal(err)
	}
	exe, err := b.BuildEmitted(t.Context(), dir, files)
	if err != nil {
		t.Fatal(err)
	}
	got := reported(t, dir, exe, "--max-states", "300")

	// Verify
	if got != want || !strings.HasPrefix(got, `{"states": 300,`) {
		t.Errorf("the emitted model reported\n%s\nwant\n%s", got, want)
	}
}

func TestEmitWritesTheTransitionsAsCodeAndHoldsNoIR(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	in := inputs(t, exampleDiagram, "")

	// Execute
	files, err := b.Emit(t.Context(), EmitInputs{Diagram: in.Diagram, Defs: []string{filepath.Join(example, "defs", "defs.go")}, Checks: NoChecks})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["diagram.json"]; ok {
		t.Error("the files hold diagram.json, want no IR")
	}
	for file, want := range map[string]string{
		ModelFile:                            "func New() (model.Model, error) { return emitted.New(diagram(), checks.Module(), identity) }",
		IdentityFile:                         "package csdfmodel",
		"main.go":                            "m, err := csdfmodel.New()",
		"csdfmodel/checks/" + ChecksDataFile: "package checks",
	} {
		if !strings.Contains(string(files[file]), want) {
			t.Errorf("%s holds no %q:\n%s", file, want, files[file])
		}
	}
}

// reported is the report exe prints in dir run on args, an exit of 0 or 1
// being a report.
func reported(t *testing.T, dir, exe string, args ...string) string {
	t.Helper()
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		t.Fatalf("%s: %v", exe, err)
	}
	return string(out)
}

func TestBuildEmittedLeavesTheDirectoryOutOfTheExecutable(t *testing.T) {
	// Setup: a model built in another directory then reuses the build
	// cache, as go build -trimpath leaves the paths of the sources out.
	b := builder(t, t.TempDir())
	in := inputs(t, exampleDiagram, "")
	checks, err := os.ReadFile(in.Module)
	if err != nil {
		t.Fatal(err)
	}
	files, err := b.Emit(t.Context(), EmitInputs{Diagram: in.Diagram, Defs: []string{filepath.Join(example, "defs", "defs.go")}, Checks: checks})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()

	// Execute
	exe, err := b.BuildEmitted(t.Context(), dir, files)
	if err != nil {
		t.Fatal(err)
	}

	// Verify
	data, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), dir) {
		t.Errorf("the executable holds the directory it was built in, %s", dir)
	}
}
