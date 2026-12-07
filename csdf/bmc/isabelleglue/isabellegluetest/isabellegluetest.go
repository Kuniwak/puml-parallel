// Package isabellegluetest gives a test the Isabelle glue
// (csdf/bmc/isabelleglue).
package isabellegluetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proverenv"
)

// Glue is the absolute path of the Isabelle glue to test: $CSDF_ISABELLE_GLUE,
// else bin/isabelleglue of csdf/bmc/isabelleglue, which runs isabelle.
// Without isabelle on the PATH t is skipped, unless CSDF_REQUIRE_PROVERS
// names isabelle or all, which fails t instead.
func Glue(t testing.TB) string {
	t.Helper()
	if path := os.Getenv(isabelleglue.Choice.Variable); path != "" {
		found, err := exec.LookPath(path)
		if err != nil {
			t.Fatalf("$%s: %v", isabelleglue.Choice.Variable, err)
		}
		return abs(t, found)
	}
	if _, err := exec.LookPath("isabelle"); err != nil {
		if proverenv.Required("isabelle") {
			t.Fatalf("%s requires isabelle but it is not found: %v", proverenv.Variable, err)
		}
		t.Skipf("isabelle is not found: %v", err)
	}
	_, here, _, _ := runtime.Caller(0)
	return abs(t, filepath.Join(filepath.Dir(here), "..", filepath.FromSlash(isabelleglue.Script)))
}

func abs(t testing.TB, path string) string {
	t.Helper()
	p, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
