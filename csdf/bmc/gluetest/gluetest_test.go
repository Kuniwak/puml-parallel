package gluetest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
)

// recorder is a testing.TB that records the failures reported to it.
type recorder struct {
	testing.TB
	errors []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func TestAssertSameLinesFailsCleanlyOnAnAnswerPastTheRequests(t *testing.T) {
	// Setup
	requests := filepath.Join(t.TempDir(), "requests.jsonl")
	if err := os.WriteFile(requests, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &recorder{TB: t}

	// Execute
	gluetest.AssertSameLines(r, requests, []byte("a\nb\n"), []byte("a\nc\n"))

	// Assert
	if len(r.errors) != 1 || !strings.Contains(r.errors[0], "request 2 (none)") {
		t.Errorf("got failures %q; want one naming request 2 as no request", r.errors)
	}
}

func TestPythonGlueRunsTheReferenceGlueWhereCsdfbmcIsImportable(t *testing.T) {
	// Execute
	cmd := gluetest.PythonGlue(t)

	// Assert
	if got := cmd.Args[len(cmd.Args)-2:]; got[0] != "-m" || got[1] != "csdfbmc.python_glue" {
		t.Errorf("args %q, want them to end with -m csdfbmc.python_glue", cmd.Args)
	}
	if _, err := os.Stat(filepath.Join(cmd.Dir, "csdfbmc", "python_glue.py")); err != nil {
		t.Errorf("csdfbmc is not importable at %s: %v", cmd.Dir, err)
	}
}

func TestFakeSaysHelloAndAnswersEveryRequest(t *testing.T) {
	tests := map[string]struct {
		hello, answer string
	}{
		"plain lines":                {hello: `{"protocol": 3}`, answer: `{"value": 1}`},
		"lines quoting and escaping": {hello: `{"language": "it's"}`, answer: `{"error": "a\\nb %s"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmd := gluetest.Fake(tt.hello, tt.answer)
			cmd.Stdin = strings.NewReader("{}\n{}\n{}\n")

			// Execute
			out, err := cmd.Output()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if want := tt.hello + "\n" + tt.answer + "\n" + tt.answer + "\n"; string(out) != want {
				t.Errorf("got %q, want %q", out, want)
			}
		})
	}
}

func TestFakeThenSaysHelloAndRunsTheScript(t *testing.T) {
	// Setup
	cmd := gluetest.FakeThen(`{"protocol": 3}`, "read line; echo done")
	cmd.Stdin = strings.NewReader("{}\n{}\n")

	// Execute
	out, err := cmd.Output()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\"protocol\": 3}\ndone\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestErrorsOnlyDropsTheMessageOfEveryErrorAndKeepsTheOtherAnswers(t *testing.T) {
	// Setup
	answers := []byte("{\"error\": \"a\"}\n{\"lifted\": null}\n{\"error\": \"b\"}\n")

	// Execute
	got := gluetest.ErrorsOnly(answers)

	// Assert
	want := "{\"error\": ...}\n{\"lifted\": null}\n{\"error\": ...}\n"
	if string(got) != want {
		t.Errorf("got %q; want %q", got, want)
	}

	// Teardown: nothing to undo.
}
