package isabelle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/isabelle"
)

func TestUnpackWritesTheMLTheGlueLoadsAndTheConstructTable(t *testing.T) {
	// Setup
	dir := t.TempDir()

	// Execute
	err := isabelle.Unpack(dir)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{isabelle.Main, "Json.ML", "Markers.ML", "Protocol.ML", "Main.ML", "constructs.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s not written: %v", name, err)
		}
	}

	// Teardown: t.TempDir removes the directory.
}
