// Package leangluetest finds the Lean glue for a test (csdf/bmc/leanglue).
package leangluetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proverenv"
)

// Variable names the Lean glue to test, a setting of the tests alone (no
// command reads it).
const Variable = "CSDF_LEAN_GLUE"

// Glue is the path of the Lean glue to test: $CSDF_LEAN_GLUE, else the one
// lake build writes in csdf/bmc/leanglue. Without it t is skipped, unless
// CSDF_REQUIRE_PROVERS names lean or all, as the CI job building it does.
func Glue(t testing.TB) string {
	t.Helper()
	found, ok := Find(t)
	if !ok {
		t.Skip("the Lean glue is not built (run lake build in csdf/bmc/leanglue)")
	}
	return found
}

// Find is the absolute path of the Lean glue Glue tests, ok false when it
// is not built; when CSDF_REQUIRE_PROVERS names lean or all, a glue not
// built fails t instead.
func Find(t testing.TB) (string, bool) {
	t.Helper()
	found, path, err := find()
	if err != nil && proverenv.Required("lean") {
		t.Fatalf("%s requires lean but the Lean glue %s is not built: %v", proverenv.Variable, path, err)
	}
	return found, err == nil
}

func find() (found, path string, err error) {
	path = os.Getenv(Variable)
	if path == "" {
		_, here, _, _ := runtime.Caller(0)
		path = filepath.Join(filepath.Dir(here), "..", filepath.FromSlash(leanglue.Built))
	}
	found, err = exec.LookPath(path)
	if err != nil {
		return "", path, err
	}
	found, err = filepath.Abs(found)
	return found, path, err
}

// EvaluatorArgs are the arguments -evaluator lean=GLUE ARGS... naming the
// Lean glue Glue tests, given args, such as its DEFS. Without it t is
// skipped, or fails as Glue says.
func EvaluatorArgs(t testing.TB, args ...string) []string {
	t.Helper()
	return []string{"-evaluator", strings.Join(append([]string{"lean=" + Glue(t)}, args...), " ")}
}

// OnPath is a directory holding the Lean glue Glue tests as csdfglue-lean,
// the default glue of a diagram recording lean, for a test to put on the
// PATH. Without it t is skipped, or fails as Glue says.
func OnPath(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Symlink(Glue(t), filepath.Join(dir, "csdfglue-lean")); err != nil {
		t.Fatal(err)
	}
	return dir
}
