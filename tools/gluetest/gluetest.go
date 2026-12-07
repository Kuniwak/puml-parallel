// Package gluetest names the glues a composing tool is given, as the cases
// of the tests that run a tool with each.
package gluetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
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
		pythontest.Require(t)
	}
}

// PythonGlues are the reference glue of the protocol named both ways a tool
// takes it, root being the repository root relative to the test.
func PythonGlues(root string) []Glue {
	return []Glue{
		{Name: "-evaluator", Args: []string{"-evaluator", "python=sh -c 'cd " + root + " && exec python3 -E -s -B -m csdfbmc.python_glue'"}, NeedsPython: true},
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

// EnvRecordingGo is a go command, goCmd, that records the value of the
// environment variable name it runs in and fails; recorded is the value
// it recorded.
func EnvRecordingGo(t *testing.T, name string) (goCmd string, recorded func() (string, error)) {
	t.Helper()
	dir := t.TempDir()
	got := filepath.Join(dir, "recorded")
	goCmd = filepath.Join(dir, "go")
	if err := os.WriteFile(goCmd, []byte("#!/bin/sh\nprintf '%s' \"$"+name+"\" > '"+got+"'\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return goCmd, func() (string, error) {
		bs, err := os.ReadFile(got)
		return string(bs), err
	}
}

// BuiltGoGlue is the path of csdfglue-go built from its package
// (tools/csdfglue-go) into a directory of t's, t being skipped as
// RequireGoBuild says.
func BuiltGoGlue(t testing.TB) string {
	t.Helper()
	RequireGoBuild(t)
	_, here, _, _ := runtime.Caller(0)
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", bin, filepath.Join(filepath.Dir(here), "..", "csdfglue-go")).CombinedOutput(); err != nil {
		t.Fatalf("go build csdfglue-go: %v\n%s", err, out)
	}
	return filepath.Join(bin, "csdfglue-go")
}

// FakeGlue writes, in dir, the script name of a glue whose hello reports
// language, providing and supporting nothing, which records its arguments
// in dir when it starts (Started), and is its path.
func FakeGlue(t testing.TB, dir, name, language string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	script := `#!/bin/sh
echo "$@" > "` + filepath.Join(dir, name+".started") + `"
read line
printf '{"protocol": 3, "language": "` + language + `", "provides": []}\n'
while read line; do printf '{"error": "unasked"}\n'; done
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// Started says whether the fake glue name of dir (FakeGlue) was started,
// and with what arguments.
func Started(dir, name string) (string, bool) {
	bs, err := os.ReadFile(filepath.Join(dir, name+".started"))
	return strings.TrimSpace(string(bs)), err == nil
}
