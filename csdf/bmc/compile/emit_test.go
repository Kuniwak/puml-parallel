package compile

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// emitted writes files under dir.
func emitted(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	for p, bs := range files {
		f := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, bs, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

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
	want, _ := exec.Command(exampleExecutable(t), exampleDiagram, "--json", "--max-states", "300").Output()

	// Execute
	files, err := b.Emit(EmitInputs{Diagram: in.Diagram, Defs: []string{filepath.Join(example, "defs", "defs.go")}, Checks: checks})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	emitted(t, dir, files)
	build := exec.Command(b.Go, "build", "-o", "check", ".")
	build.Dir = dir
	build.Env = b.environ()
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	got, _ := exec.Command(filepath.Join(dir, "check"), "--max-states", "300").Output()
	if string(got) != string(want) || !strings.HasPrefix(string(got), `{"states": 300,`) {
		t.Errorf("the emitted model reported\n%s\nwant\n%s", got, want)
	}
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
