package csdfbmc_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
)

func TestMaterializeWritesThePackageOnceUnderAContentHash(t *testing.T) {
	root := t.TempDir()

	first, err := csdfbmc.Materialize(root)
	if err != nil {
		t.Fatalf("Materialize() error = %v", err)
	}
	if !strings.HasPrefix(first, root) {
		t.Errorf("Materialize() = %q, want a directory under %q", first, root)
	}
	for _, name := range []string{"__init__.py", "__main__.py", "checkpoint.py", "checks.py", "cli.py", "cone.py", "construct_table.py", "csdfbuiltin.py", "environment.py", "explore.py", "formal.py", "formula.py", "lifting.py", "meaning.py", "model.py", "next.py", "nl_glue.py", "parallel.py", "por.py", "progress.py", "protocol.py", "prover_glue.py", "prover_markers.py", "python_boundaries.py", "python_glue.py", "python_markers.py", "randomwalk.py", "shapes.py", "stopping.py", "symmetry.py", "values.py"} {
		if _, err := os.Stat(filepath.Join(first, "csdfbmc", name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(first, "csdfbmc", "embed_test.go")); err == nil {
		t.Error("Materialize() wrote a Go file; only the Python sources belong there")
	}

	second, err := csdfbmc.Materialize(root)
	if err != nil {
		t.Fatalf("second Materialize() error = %v", err)
	}
	if second != first {
		t.Errorf("second Materialize() = %q, want the same directory %q", second, first)
	}
}

func TestMaterializedPackageRunsUnderPython(t *testing.T) {
	// Setup
	py := pythontest.Require(t)
	dir, err := csdfbmc.Materialize(t.TempDir())
	if err != nil {
		t.Fatalf("Materialize() error = %v", err)
	}
	cmd := exec.Command(py, watched(secondsLeft(t), csdfbmc.PythonArgs(dir, "--help"))...)
	cmd.Dir = t.TempDir() // not the repository: the materialized copy must stand alone

	// Execute
	out, err := cmd.CombinedOutput()

	// Assert
	if err != nil || !strings.Contains(string(out), "usage: csdfirbmc") {
		t.Fatalf("python -m csdfbmc --help: %v\n%s", err, out)
	}
}
