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
)

// Glue is the path of the Lean glue to test: $CSDF_LEAN_GLUE, else the one
// lake build writes in csdf/bmc/leanglue. Without it t is skipped, unless
// CSDF_REQUIRE_PROVERS names lean or all, as the CI job building it does.
func Glue(t testing.TB) string {
	t.Helper()
	found, path, err := find()
	if err == nil {
		return found
	}
	if required() {
		t.Fatalf("CSDF_REQUIRE_PROVERS requires lean but the Lean glue %s is not built: %v", path, err)
	}
	t.Skipf("the Lean glue %s is not built (run lake build in csdf/bmc/leanglue): %v", path, err)
	return ""
}

// Find is the absolute path of the Lean glue Glue tests, ok false when it
// is not built; when CSDF_REQUIRE_PROVERS names lean or all, a glue not
// built fails t instead.
func Find(t testing.TB) (string, bool) {
	t.Helper()
	found, path, err := find()
	if err != nil && required() {
		t.Fatalf("CSDF_REQUIRE_PROVERS requires lean but the Lean glue %s is not built: %v", path, err)
	}
	return found, err == nil
}

func required() bool {
	for _, p := range strings.Split(os.Getenv("CSDF_REQUIRE_PROVERS"), ",") {
		if p := strings.TrimSpace(p); p == "lean" || p == "all" {
			return true
		}
	}
	return false
}

func find() (found, path string, err error) {
	path = os.Getenv(leanglue.Choice.Variable)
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
