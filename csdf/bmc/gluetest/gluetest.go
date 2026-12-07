// Package gluetest runs a glue on a file of requests and compares its
// answers line by line, for the conformance tests of the glues
// (csdf/bmc/leanglue, csdf/bmc/nlglue) against csdfbmc's, and gives tests
// glues to run: the reference glue and fakes saying what a test gives,
// and the hello opening a session with one.
package gluetest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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

// Answers is what cmd answers the requests of the file at requestsPath.
func Answers(t testing.TB, cmd *exec.Cmd, requestsPath string) []byte {
	t.Helper()
	requests, err := os.ReadFile(requestsPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin = bytes.NewReader(requests)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v\n%s", cmd, err, stderr.String())
	}
	return out
}

// AssertSameLines fails t on each line got answers the requests of the file
// at requestsPath otherwise than want; a line past the requests is named
// as no request.
func AssertSameLines(t testing.TB, requestsPath string, got, want []byte) {
	t.Helper()
	requests, err := os.ReadFile(requestsPath)
	if err != nil {
		t.Fatal(err)
	}
	asked := strings.Split(string(requests), "\n")
	g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	if len(g) != len(w) {
		t.Errorf("%d answers; want %d", len(g)-1, len(w)-1)
	}
	for k := 0; k < len(g) && k < len(w); k++ {
		if g[k] != w[k] {
			request := "(none)"
			if k < len(asked) {
				request = asked[k]
			}
			t.Errorf("request %d %s\n got  %s\n want %s", k+1, request, g[k], w[k])
		}
	}
}

// Read is the content of the file at path, the answers a glue is expected
// to give.
func Read(t testing.TB, path string) []byte {
	t.Helper()
	bs, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

// Golden is the content of the file at path, as Read. With update it writes
// got there instead and skips t: an expectation written from got would assert
// nothing.
func Golden(t testing.TB, path string, update bool, got []byte) []byte {
	t.Helper()
	if update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Skipf("-update wrote %s", path)
	}
	return Read(t, path)
}

// ErrorsOnly is answers with the message of every error dropped, for a test
// holding a glue to another's answers but for the words of its errors.
func ErrorsOnly(answers []byte) []byte {
	lines := bytes.SplitAfter(answers, []byte("\n"))
	for i, l := range lines {
		if bytes.HasPrefix(l, []byte(`{"error": `)) {
			lines[i] = []byte("{\"error\": ...}\n")
		}
	}
	return bytes.Join(lines, nil)
}

// Abs is the absolute path of path, failing t when there is none.
func Abs(t testing.TB, path string) string {
	t.Helper()
	p, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
