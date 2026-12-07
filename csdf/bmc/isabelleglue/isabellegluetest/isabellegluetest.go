// Package isabellegluetest gives a test the Isabelle glue
// (csdf/bmc/isabelleglue) as a command, built once by go build from
// isabellegluetest/glue.
package isabellegluetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/proverenv"
)

var (
	once     sync.Once
	dir      string
	built    string
	buildErr error
)

// Main runs the tests of m and then removes the glue's command Glue built,
// for the TestMain of a package testing with it.
func Main(m *testing.M) int {
	code := m.Run()
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
	return code
}

// Glue is the path of the Isabelle glue's command, which Main removes
// after the tests. Without isabelle on the
// PATH t is skipped, unless CSDF_REQUIRE_PROVERS names isabelle or all,
// which fails t instead.
func Glue(t testing.TB) string {
	t.Helper()
	Require(t)
	once.Do(func() { built, buildErr = build() })
	if buildErr != nil {
		t.Fatalf("cannot build the Isabelle glue's command: %v", buildErr)
	}
	return built
}

// Require is the path of isabelle on the PATH. Without it t is skipped,
// unless CSDF_REQUIRE_PROVERS names isabelle or all, which fails t instead.
func Require(t testing.TB) string {
	t.Helper()
	path, err := exec.LookPath("isabelle")
	if err != nil {
		if proverenv.Required("isabelle") {
			t.Fatalf("%s requires isabelle but it is not found: %v", proverenv.Variable, err)
		}
		t.Skipf("isabelle is not found: %v", err)
	}
	return path
}

func build() (string, error) {
	var err error
	dir, err = os.MkdirTemp("", "isabellegluetest")
	if err != nil {
		return "", err
	}
	_, here, _, _ := runtime.Caller(0)
	out := filepath.Join(dir, "glue")
	cmd := exec.Command("go", "build", "-o", out, ".")
	cmd.Dir = filepath.Join(filepath.Dir(here), "glue")
	if msg, err := cmd.CombinedOutput(); err != nil {
		return "", &buildError{err: err, output: string(msg)}
	}
	return out, nil
}

type buildError struct {
	err    error
	output string
}

func (e *buildError) Error() string { return e.err.Error() + "\n" + e.output }
