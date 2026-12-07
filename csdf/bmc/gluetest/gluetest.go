// Package gluetest gives tests glues to run: the reference glue and fakes
// saying what a test gives, and the hello opening a session with one.
package gluetest

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
)

// Hello is the request opening a session of protocol 3 with a glue, the
// first line of the requests a test gives one.
const Hello = `{"op": "hello", "protocol": 3}` + "\n"

// Python is the command running python3 -m module with args at the root of
// the repository, where csdfbmc is importable, skipping t when python3 is not
// on the PATH.
func Python(t testing.TB, module string, args ...string) *exec.Cmd {
	t.Helper()
	python := pythontest.Require(t)
	_, here, _, _ := runtime.Caller(0)
	cmd := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", module}, args...)...)
	cmd.Dir = filepath.Join(filepath.Dir(here), "..", "..", "..")
	return cmd
}

// PythonGlue is the command running the reference glue, csdfbmc.python_glue,
// skipping t as Python does.
func PythonGlue(t testing.TB) *exec.Cmd {
	t.Helper()
	return Python(t, "csdfbmc.python_glue")
}

// Fake is the command of a glue that says hello and answers every request
// after it with answer, each a line of JSON.
func Fake(hello, answer string) *exec.Cmd {
	return FakeThen(hello, `while read line; do printf '%s\n' "$2"; done`, answer)
}

// FakeThen is the command of a glue that says hello, a line of JSON, and then
// runs the shell script script, args its parameters from $2 on.
func FakeThen(hello, script string, args ...string) *exec.Cmd {
	return exec.Command("sh", append([]string{"-c", `read line; printf '%s\n' "$1"; ` + script, "sh", hello}, args...)...)
}
