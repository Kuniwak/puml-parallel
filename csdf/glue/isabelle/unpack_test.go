package isabelle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/isabelle"
)

func TestUnpackWritesTheMLTheGlueLoadsTheConstructTableAndTheBaseLibrary(t *testing.T) {
	// Setup
	dir := t.TempDir()

	// Execute
	err := isabelle.Unpack(dir)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{isabelle.Main, "Json.ML", "Markers.ML", "Emit.ML", "Protocol.ML", "Main.ML", "constructs.json", filepath.Join("library", "Csdf_Value.thy"), filepath.Join("library", "Csdf_Model.thy")} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s not written: %v", name, err)
		}
	}

	// Teardown: t.TempDir removes the directory.
}
