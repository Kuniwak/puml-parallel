package toolinput

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

func TestReadTraceInputsAcceptsAnEmptyExplicitListWithANote(t *testing.T) {
	// Arrange
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader("path\n")

	// Act
	traces, err := ReadTraceInputs("d.puml", nil, "-", spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if len(traces) != 0 {
		t.Errorf("want no trace, got %d", len(traces))
	}
	if !strings.Contains(spy.Stderr.String(), "no trace was given") {
		t.Errorf("want a note that no trace was given, got stderr %q", spy.Stderr.String())
	}
}

func TestReadTraceInputsRefusesNoTraceAndNoList(t *testing.T) {
	// Arrange
	spy := cli.SpyProcInout()

	// Act
	_, err := ReadTraceInputs("d.puml", nil, "", spy.New(t.Context()))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "want at least one trace JSON") {
		t.Errorf("want the error of no trace, got %v", err)
	}
}
