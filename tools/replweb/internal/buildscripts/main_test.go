package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunWritesTheScriptsOfAPageAndOfATutorialCompiled(t *testing.T) {
	tsc, err := filepath.Abs("../../../../node_modules/.bin/tsc")
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "embedded")

	if err := run(out, []string{tsc}); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"app.js", "worker.js", "messages.js", "page.js", "tutorial.js", "tutorial_messages.js"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("no %s: %v", name, err)
		}
	}
}
