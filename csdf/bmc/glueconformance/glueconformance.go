// Package glueconformance runs a glue on a file of requests and compares its
// answers line by line, for the conformance tests of the glues
// (csdf/bmc/leanglue, csdf/bmc/nlglue) against csdfbmc's.
package glueconformance

import (
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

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

// Verbatim is answers as they are, for a test holding a glue to another's
// answers byte for byte; ErrorsOnly is its counterpart.
func Verbatim(answers []byte) []byte { return answers }

// Offering is the comparison of a glue held to the answers of a reference
// glue offering other services: answers with the provides and supports of
// the hello, the line holding both, written as the glue's, provides and
// supports, in order. Each glue's test states the services of its glue.
func Offering(provides, supports []string) func(answers []byte) []byte {
	p, s := []byte(`"provides": `+pyvalue.Dumps(words(provides))), []byte(`"supports": `+pyvalue.Dumps(words(supports)))
	return func(answers []byte) []byte {
		lines := bytes.SplitAfter(answers, []byte("\n"))
		for i, l := range lines {
			if providesList.Match(l) && supportsList.Match(l) {
				lines[i] = supportsList.ReplaceAllLiteral(providesList.ReplaceAllLiteral(l, p), s)
			}
		}
		return bytes.Join(lines, nil)
	}
}

var (
	providesList = regexp.MustCompile(`"provides": \[[^\]]*\]`)
	supportsList = regexp.MustCompile(`"supports": \[[^\]]*\]`)
)

// words is ws as a list of values a glue answers.
func words(ws []string) pyvalue.List {
	l := make(pyvalue.List, len(ws))
	for i, w := range ws {
		l[i] = w
	}
	return l
}
