// Package gluetest names the glues a composing tool is given, as the cases
// of the tests that run a tool with each.
package gluetest

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Glue is a glue a composing tool is given, as a test case: Name names the
// case, Args the tool's arguments naming it, and NeedsPython says whether
// it runs python3, without which the case is skipped (Require).
type Glue struct {
	Name        string
	Args        []string
	NeedsPython bool
}

// Require skips t when g needs what is not there.
func (g Glue) Require(t testing.TB) {
	t.Helper()
	if g.NeedsPython {
		RequirePython(t)
	}
}

// RequirePython skips t when python3 is not on the PATH.
func RequirePython(t testing.TB) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
}

// PythonGlues are the reference glue of the protocol named both ways a tool
// takes it, root being the repository root relative to the test.
func PythonGlues(root string) []Glue {
	return []Glue{
		{Name: "-evaluator", Args: []string{"-evaluator", "sh -c 'cd " + root + " && exec python3 -E -s -B -m csdfbmc.python_glue'"}, NeedsPython: true},
		{Name: "-evaluator-module", Args: []string{"-evaluator-module", "csdfbmc.python_glue"}, NeedsPython: true},
	}
}

// RequireGoBuild skips t as RequireGo does, and under -short, a go build
// being slow.
func RequireGoBuild(t testing.TB) {
	t.Helper()
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	RequireGo(t)
}

// RequireGo skips t when go is not on the PATH.
func RequireGo(t testing.TB) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the PATH")
	}
}

// BuiltGoGlue is the path of csdfglue-go built from its package at dir
// into a directory of t's, t being skipped as RequireGoBuild says.
func BuiltGoGlue(t testing.TB, dir string) string {
	t.Helper()
	RequireGoBuild(t)
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", bin, dir).CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", dir, err, out)
	}
	return filepath.Join(bin, "csdfglue-go")
}
