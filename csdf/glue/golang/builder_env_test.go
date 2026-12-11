package golang_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// The builder runs the go command in the environment it is given, the
// glue's own.
func TestTheBuilderBuildsInTheEnvironmentGiven(t *testing.T) {
	// Setup: a go command that records $MARK and fails.
	goCmd, recorded := gluetest.EnvRecordingGo(t, "MARK")
	defs := filepath.Join(t.TempDir(), "defs.go")
	if err := os.WriteFile(defs, []byte("package defs\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err := golang.NewBuilder(t.Context(), []string{defs}, goCmd, t.TempDir(), []string{"MARK=of the tool"})

	// Assert
	mark, rerr := recorded()
	if err == nil || rerr != nil || mark != "of the tool" {
		t.Errorf("err = %v, $MARK %q (%v); want an error and %q", err, mark, rerr, "of the tool")
	}

	// Teardown: nothing to undo.
}
