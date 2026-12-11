package bmc_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/google/go-cmp/cmp"
)

// declaredData is the checks data of the checks module declared, its
// types given by the DEFS declaredDefs.
const declaredData = `{"csdf-checks": 2, "types": {"n": "Counts", "x": "Counts"}, "environment": {"$_0 が 正": true}}`

// declaredDefs are the DEFS giving the types of declaredData.
const declaredDefs = "def Counts():\n    return (0, 1, 2, 3)\n"

func TestSuggesterOfChecksDataSuggestsWhatTheChecksModuleDoes(t *testing.T) {
	// Setup
	c := newChecker(t)
	dir := t.TempDir()
	data, defs := filepath.Join(dir, "checks.json"), filepath.Join(dir, "defs.py")
	if err := os.WriteFile(data, []byte(declaredData), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defs, []byte(declaredDefs), 0o644); err != nil {
		t.Fatal(err)
	}
	want, err := c.suggester(t, c.checks).Next(zero, 0)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := c.suggesterOf(t, bmc.Checker{Checks: data, EvaluatorModule: "csdfbmc.python_glue " + defs}).Next(zero, 0)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Errorf("want the 4 values of x, got %v", got)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Next() mismatch (-checks module +checks data):\n%s", diff)
	}
}
