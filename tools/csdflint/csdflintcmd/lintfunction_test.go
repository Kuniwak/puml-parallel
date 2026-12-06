package csdflintcmd_test

import (
	"encoding/csv"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncReportsANextStatePostThePythonGlueDoesNotRead(t *testing.T) {
	// Setup: the start post reads, the other calls a function no
	// definition gives.
	path := filepath.Join("testdata", "nextstatefunc.puml")

	// Execute
	exitStatus, spy := run("-evaluator", pythonGlue(t), path)

	// Assert
	if exitStatus != 1 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 1, got %d", exitStatus)
	}
	r := csv.NewReader(strings.NewReader(spy.Stdout.String()))
	r.Comma = '\t'
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var got [][]string
	for _, row := range rows[1:] {
		got = append(got, row[:5])
	}
	want := [][]string{{path, "8", "8", "atom-not-in-language", "ERROR"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
	if prefix := "The next-state function `Dec($n)` is not one the glue reads: "; len(rows) == 2 && !strings.HasPrefix(rows[1][5], prefix) {
		t.Errorf("want a message starting %q, got %q", prefix, rows[1][5])
	}
}
