package glueconformance_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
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
	glueconformance.AssertSameLines(r, requests, []byte("a\nb\n"), []byte("a\nc\n"))

	// Assert
	if len(r.errors) != 1 || !strings.Contains(r.errors[0], "request 2 (none)") {
		t.Errorf("got failures %q; want one naming request 2 as no request", r.errors)
	}
}

func TestErrorsOnlyDropsTheMessageOfEveryErrorAndKeepsTheOtherAnswers(t *testing.T) {
	// Setup
	answers := []byte("{\"error\": \"a\"}\n{\"lifted\": null}\n{\"error\": \"b\"}\n")

	// Execute
	got := glueconformance.ErrorsOnly(answers)

	// Assert
	want := "{\"error\": ...}\n{\"lifted\": null}\n{\"error\": ...}\n"
	if string(got) != want {
		t.Errorf("got %q; want %q", got, want)
	}

	// Teardown: nothing to undo.
}

func TestVerbatimKeepsTheAnswersAsTheyAre(t *testing.T) {
	// Setup
	answers := []byte("{\"error\": \"a\"}\n{\"lifted\": null}\n")

	// Execute
	got := glueconformance.Verbatim(answers)

	// Assert
	if string(got) != string(answers) {
		t.Errorf("got %q; want %q", got, answers)
	}

	// Teardown: nothing to undo.
}
