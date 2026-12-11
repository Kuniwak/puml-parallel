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

func TestErrorsOnlyAndVerbatimShowTheAnswersAsTheirComparisonSays(t *testing.T) {
	// Setup
	answers := []byte("{\"error\": \"a\"}\n{\"lifted\": null}\n{\"error\": \"b\"}\n")
	tests := map[string]struct {
		as   func([]byte) []byte
		want string
	}{
		"ErrorsOnly drops the message of every error": {glueconformance.ErrorsOnly, "{\"error\": ...}\n{\"lifted\": null}\n{\"error\": ...}\n"},
		"Verbatim keeps the answers as they are":      {glueconformance.Verbatim, string(answers)},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.as(answers)

			// Assert
			if string(got) != tt.want {
				t.Errorf("got %q; want %q", got, tt.want)
			}

			// Teardown: nothing to undo.
		})
	}
}

func TestOfferingShowsTheHelloOfTheReferenceWithTheServicesOfTheGlue(t *testing.T) {
	// Setup
	answers := []byte("{\"error\": \"say hello first\"}\n" +
		"{\"language\": \"lean\", \"protocol\": 3, \"provides\": [\"proof\", \"rendering\", \"emit\"], \"markers\": \"2\", \"supports\": [\"lift\"]}\n" +
		"{\"files\": {}}\n")
	want := "{\"error\": \"say hello first\"}\n" +
		"{\"language\": \"lean\", \"protocol\": 3, \"provides\": [\"proof\", \"rendering\"], \"markers\": \"2\", \"supports\": [\"lift\", \"lint\"]}\n" +
		"{\"files\": {}}\n"

	// Execute
	got := glueconformance.Offering([]string{"proof", "rendering"}, []string{"lift", "lint"})(answers)

	// Assert
	if string(got) != want {
		t.Errorf("got %q; want %q", got, want)
	}
}
