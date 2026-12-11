package bmc_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// declaredData is the checks data of the checks module declared.
const declaredData = `{"csdf-checks": 1, "types": {"n": {"values": [0, 1, 2, 3]}, "x": {"values": [0, 1, 2, 3]}}, "environment": {"$_0 が 正": true}}`

func TestSuggesterOfChecksDataSuggestsWhatTheChecksModuleDoes(t *testing.T) {
	// Setup
	c := newChecker(t)
	data := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(data, []byte(declaredData), 0o644); err != nil {
		t.Fatal(err)
	}
	want, err := c.suggester(t, c.checks).Next(zero, 0)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := c.suggester(t, data).Next(zero, 0)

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
