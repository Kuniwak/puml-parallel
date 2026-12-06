// Package webtest stands in for what a test of a page would otherwise
// compile, and writes the files of a tutorial scenario it reads.
package webtest

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
)

// Scripts is the Source of a script of each of names, each a comment
// naming itself: what a test of a page that does not run the scripts
// gives in place of compiled ones.
func Scripts(names []string) scriptload.Source {
	return func() (fs.FS, error) {
		scripts := fstest.MapFS{}
		for _, name := range names {
			scripts[name] = &fstest.MapFile{Data: []byte("// " + name + "\n")}
		}
		return scripts, nil
	}
}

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
