package csdflintcmd_test

import (
	"encoding/csv"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

func TestNewMainFuncReportsANextStatePostThePythonGlueDoesNotRead(t *testing.T) {
	// Setup: the start post reads, the other calls a function no
	// definition gives.
	path := filepath.Join("testdata", "nextstatefunc.puml")

	// Execute
	pythontest.Require(t)
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", gluetest.Evaluator(glueEnv, "python"), path)

	// Assert
	if exitStatus != 1 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 1, got %d", exitStatus)
	}
	r := csv.NewReader(strings.NewReader(spy.Stdout.String()))
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("want the header and one finding, got %q", rows)
	}
	prefix := "The next-state function `Dec($n)` is not one the glue reads: "
	if message := rows[1][len(rows[1])-1]; strings.HasPrefix(message, prefix) {
		rows[1][len(rows[1])-1] = prefix
	}
	want := []string{path, "9", "9", "atom-not-in-language", "ERROR", prefix}
	if !slices.Equal(want, rows[1]) {
		t.Error(cmp.Diff(want, rows[1]))
	}
}
