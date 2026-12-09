package compile

import (
	"os/exec"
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
	out, _ := exec.Command(exe, exampleDiagram, "--all").Output()
	want, _ := exec.Command(exampleExecutable(t), exampleDiagram, "--all").Output()
	if !strings.HasPrefix(string(out), "states: 2830\n") || string(out) != string(want) {
		t.Errorf("the executable of the checks module printed\n%s\nand that of the checks data\n%s", out, want)
	}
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
