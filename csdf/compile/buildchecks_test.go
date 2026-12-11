package compile

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildTakesTheChecksModuleOfADirectoryAsTheChecksData(t *testing.T) {
	// Setup: the checks module of the example's checks data, written in Go.
	b := builder(t, filepath.Join(cacheRoot, "checksmodule"))

	// Execute
	exe, err := b.Build(t.Context(), inputs(t, exampleDiagram, "testdata/printer_retry_module"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	nextAgrees(t, exe, exampleDiagram)
}

func TestBuildRefusesChecksDataNamingNoFunctionOfTheDefinitions(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())

	// Execute
	_, err := b.Build(t.Context(), inputs(t, exampleDiagram, "testdata/checksdata/undefined.json"))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "NoSuchFunction") {
		t.Errorf("err = %v, want one naming NoSuchFunction", err)
	}
}
