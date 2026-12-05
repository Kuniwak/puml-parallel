package compile

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildTakesChecksDataInPlaceOfTheChecksModule(t *testing.T) {
	// Setup
	b := builder(t, filepath.Join(cacheRoot, "checksdata"))

	// Execute
	exe, err := b.Build(inputs(t, exampleDiagram, filepath.Join(example, "checks.json")))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command(exe, exampleDiagram, "--all").Output()
	want, _ := exec.Command(exampleExecutable(t), exampleDiagram, "--all").Output()
	if !strings.HasPrefix(string(out), "states: 2616\n") || string(out) != string(want) {
		t.Errorf("the executable of the checks data printed\n%s\nand that of the checks module\n%s", out, want)
	}
}

func TestBuildRefusesChecksDataNamingNoFunctionOfTheDefinitions(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())

	// Execute
	_, err := b.Build(inputs(t, exampleDiagram, "testdata/checksdata/undefined.json"))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "NoSuchFunction") {
		t.Errorf("err = %v, want one naming NoSuchFunction", err)
	}
}
