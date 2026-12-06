package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial"
	"github.com/Kuniwak/puml-parallel/v14/internal/tsctest"
)

func TestRunWritesTheScriptsOfAPageAndOfATutorialCompiled(t *testing.T) {
	// Setup
	out := filepath.Join(t.TempDir(), "embedded")

	// Execute
	err := run(out, tsctest.Cmd(t))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range tutorial.ScriptNames {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("no %s: %v", name, err)
		}
	}
}
