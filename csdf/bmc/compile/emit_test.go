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
	if err := WriteFiles(dir, files); err != nil {
		t.Fatal(err)
	}
	build := exec.Command(b.Go, "build", "-o", "check", ".")
	build.Dir = dir
	build.Env = b.environ()
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	got := reported(t, dir, filepath.Join(dir, "check"), "--max-states", "300")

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

func TestEmitRefusesTheChecksDataNamingAFunctionTheDefinitionsDoNotDefine(t *testing.T) {
	// Setup
	b := Builder{ModulePath: "example.org/m", Sources: os.DirFS(t.TempDir())}
	checks := []byte(`{"csdf-checks": 1, "types": {}, "invariants": [{"name": "p", "holds": "Nowhere"}]}`)

	// Execute
	_, err := b.Emit(EmitInputs{Diagram: []byte(`{}`), Checks: checks})

	// Verify
	if err == nil || !strings.Contains(err.Error(), "Nowhere") {
		t.Errorf("err = %v, want one naming Nowhere", err)
	}
}
