package webtest

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestScriptsHoldsAScriptOfEachName(t *testing.T) {
	// Execute
	scripts, err := Scripts([]string{"a.js", "b.js"})()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.js", "b.js"} {
		if got, err := fs.ReadFile(scripts, name); err != nil || string(got) != "// "+name+"\n" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}

func TestWriteScenarioWritesEachFileByItsPathBesideScenarioJSON(t *testing.T) {
	// Setup
	files := map[string]string{"scenario.json": "{}", "chapters/1.md": "one"}

	// Execute
	path := WriteScenario(t, files)

	// Assert
	if filepath.Base(path) != "scenario.json" {
		t.Errorf("want the path of scenario.json, got %s", path)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(filepath.Dir(path), name))
		if err != nil || string(got) != want {
			t.Errorf("%s: want %q, got %q (%v)", name, want, got, err)
		}
	}
}
