package tutorialtest

import (
	"os"
	"path/filepath"
	"testing"
)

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
