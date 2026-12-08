// Package isabellegluetest gives a test the Isabelle glue
// (csdf/bmc/isabelleglue) as the command users run, csdfglue-isabelle,
// built once by go build.
package isabellegluetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proverenv"
	"github.com/Kuniwak/puml-parallel/v14/internal/gobuild"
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

// command is the package of the command Glue builds.
const command = "github.com/Kuniwak/puml-parallel/v14/tools/csdfglue-isabelle"

func build() (string, error) {
	var err error
	dir, err = os.MkdirTemp("", "isabellegluetest")
	if err != nil {
		return "", err
	}
	_, here, _, _ := runtime.Caller(0)
	out := filepath.Join(dir, "glue")
	if err := gobuild.Build(filepath.Dir(here), command, out); err != nil {
		return "", err
	}
	return out, nil
}

// Env is the environment of the test process with CSDF_ISABELLE naming the
// isabelle Require finds, for a test giving a command the environment
// isabelle runs in.
func Env(t testing.TB) map[string]string {
	t.Helper()
	env := cli.EnvMapOf(os.Environ())
	env["CSDF_ISABELLE"] = Require(t)
	return env
}

// FakeIsabelle is the path of a stand-in for isabelle in a directory of
// t's, answering isabelle getenv -b ISABELLE_IDENTIFIER with identifier and
// failing anything else.
func FakeIsabelle(t testing.TB, identifier string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "isabelle")
	script := "#!/bin/sh\n[ \"$*\" = 'getenv -b ISABELLE_IDENTIFIER' ] || exit 1\necho '" + identifier + "'\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
