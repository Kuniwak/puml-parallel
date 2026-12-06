package compile

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFilesWritesEachFileUnderTheDirectoryByItsSlashSeparatedPath(t *testing.T) {
	// Setup
	dir := t.TempDir()
	files := map[string][]byte{"go.mod": []byte("module m\n"), "a/b/c.go": []byte("package b\n")}

	// Execute
	err := WriteFiles(dir, files)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	for p, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil || string(got) != string(want) {
			t.Errorf("%s = %q, %v; want %q", p, got, err, want)
		}
	}
}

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
	files, err := b.Emit(EmitInputs{Diagram: in.Diagram, Defs: []string{filepath.Join(example, "defs", "defs.go")}, Checks: checks})
	if err != nil {
		t.Fatal(err)
	}
	exe, err := b.BuildEmitted(dir, files)
	if err != nil {
		t.Fatal(err)
	}
	got := reported(t, dir, exe, "--max-states", "300")

	// Verify
	if got != want || !strings.HasPrefix(got, `{"states": 300,`) {
		t.Errorf("the emitted model reported\n%s\nwant\n%s", got, want)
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
