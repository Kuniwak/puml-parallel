package witness_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/witness"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
)

func TestRunWritesTheWitnessesUnderTheDirectoryGiven(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "witnesses")
	var stdout bytes.Buffer

	// Execute
	_, err := witness.Run(t.Context(), modeltest.Chain(2), witness.Options{MaxStates: 10, Jobs: 2, Dir: dir}, &stdout)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "start.tsv")); err != nil {
		t.Errorf("start.tsv: %v", err)
	}
	if stdout.Len() == 0 {
		t.Error("stdout lists no witness")
	}
}

func TestRunRefusesOptionsWithoutABoundOrAJobAndAnEnvironmentTheModelDoesNotTake(t *testing.T) {
	tests := map[string]struct {
		options witness.Options
		want    string
	}{
		"no bound":               {options: witness.Options{Jobs: 1}, want: "witness.Run: MaxStates 0 is not positive"},
		"no job":                 {options: witness.Options{MaxStates: 1}, want: "witness.Run: Jobs 0 is not positive"},
		"an undeclared function": {options: witness.Options{MaxStates: 1, Jobs: 1, Env: map[string]bool{"f": true}}, want: `the environment gives "f", which the checks module's ENVIRONMENT does not declare`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tc.options.Dir = filepath.Join(t.TempDir(), "witnesses")

			// Execute
			_, err := witness.Run(t.Context(), modeltest.Chain(2), tc.options, &bytes.Buffer{})

			// Verify
			if err == nil || err.Error() != tc.want {
				t.Errorf("Run() error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestRunGivesADirErrorOfADirectoryNotEmpty(t *testing.T) {
	// Setup
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err := witness.Run(t.Context(), modeltest.Chain(2), witness.Options{MaxStates: 1, Jobs: 1, Dir: dir}, &bytes.Buffer{})

	// Verify
	var dirErr *witness.DirError
	if !errors.As(err, &dirErr) {
		t.Errorf("Run() error = %v, want a *witness.DirError", err)
	}
}
