package csdflintcmd_test

import (
	"path/filepath"
	"strings"
	"testing"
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
	out := spy.Stdout.String()
	if !strings.Contains(out, path+"\t8\t8\tatom-not-in-language\tERROR\tThe next-state function `Dec($n)` is not one the glue reads: ") {
		t.Errorf("want the post of line 8 reported, got %q", out)
	}
	if strings.Count(out, "\n") != 2 {
		t.Errorf("want that finding alone, got %q", out)
	}
}
