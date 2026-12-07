// Package tutorialtest writes the files of a tutorial scenario it reads.
package tutorialtest

import (
	"os"
	"path/filepath"
	"testing"
)

// WriteScenario writes files, by their paths, into a new directory of t's
// and answers the path of scenario.json there: a tutorial scenario and the
// files it names.
func WriteScenario(t testing.TB, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "scenario.json")
}
