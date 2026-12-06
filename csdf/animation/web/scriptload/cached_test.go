package scriptload

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// counted is a Source of scripts holding name, counting in n the times it
// is asked.
func counted(name string, n *int) Source {
	return func() (fs.FS, error) {
		*n++
		return fstest.MapFS{name: {Data: []byte(name)}}, nil
	}
}

func dirFS(dir string) fs.FS { return os.DirFS(dir) }

func keyOf(k string) func() (string, error) { return func() (string, error) { return k, nil } }

func TestCachedAsksTheSourceOnceForAKeyAndKeepsWhatItGave(t *testing.T) {
	// Setup
	dir := t.TempDir()
	asked := 0
	if _, err := Cached(dir)(keyOf("k"), counted("a.js", &asked))(); err != nil {
		t.Fatal(err)
	}

	// Execute
	scripts, err := Cached(dir)(keyOf("k"), counted("b.js", &asked))()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if asked != 1 {
		t.Errorf("asked the source %d times, want 1", asked)
	}
	if _, err := fs.Stat(scripts, "a.js"); err != nil {
		t.Errorf("want the scripts kept before: %v", err)
	}
}

func TestCachedAsksTheSourceForAKeyItHasNotKept(t *testing.T) {
	// Setup
	dir := t.TempDir()
	asked := 0
	if _, err := Cached(dir)(keyOf("k"), counted("a.js", &asked))(); err != nil {
		t.Fatal(err)
	}

	// Execute
	scripts, err := Cached(dir)(keyOf("other"), counted("b.js", &asked))()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(scripts, "b.js"); err != nil || asked != 2 {
		t.Errorf("want the scripts of the source asked again (asked %d times): %v", asked, err)
	}
}

func TestCachedKeepsNothingTheSourceFailedToGive(t *testing.T) {
	// Setup
	dir := t.TempDir()
	failing := func() (fs.FS, error) { return nil, errors.New("no scripts") }

	// Execute
	_, err := Cached(dir)(keyOf("k"), failing)()

	// Assert
	if err == nil {
		t.Fatal("want the failure of the source")
	}
	if entries, _ := fs.ReadDir(dirFS(dir), "."); len(entries) != 0 {
		t.Errorf("kept %v, want nothing", entries)
	}
}

func TestNoCacheAsksTheSourceEachTime(t *testing.T) {
	// Setup
	asked := 0
	src := NoCache(keyOf("k"), counted("a.js", &asked))

	// Execute
	for range 2 {
		if _, err := src(); err != nil {
			t.Fatal(err)
		}
	}

	// Assert
	if asked != 2 {
		t.Errorf("asked the source %d times, want 2", asked)
	}
}

func TestCachedThatCannotKeepGivesWhatTheSourceGave(t *testing.T) {
	// Setup: dir is a file, under which nothing can be kept.
	dir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(dir, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	asked := 0

	// Execute
	scripts, err := Cached(dir)(keyOf("k"), counted("a.js", &asked))()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(scripts, "a.js"); err != nil {
		t.Errorf("no a.js: %v", err)
	}
}
