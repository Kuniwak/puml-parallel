package dircache

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// counted is a source of v, counting in n the times it is asked.
func counted(v string, n *int) func() (string, error) {
	return func() (string, error) { *n++; return v, nil }
}

func keyOf(k string) func() (string, error) { return func() (string, error) { return k, nil } }

// inFile is the Cache keeping a string in the file v of an entry.
func inFile(dir string) Cache[string] {
	read := func(d string) (string, error) {
		bs, err := os.ReadFile(filepath.Join(d, "v"))
		return string(bs), err
	}
	write := func(v, d string) error {
		if err := os.Mkdir(d, 0o755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(d, "v"), []byte(v), 0o644)
	}
	return Dir(dir, read, write)
}

func TestDirAsksTheSourceOnlyForAKeyItHasNotKept(t *testing.T) {
	tests := map[string]struct {
		key   string
		asked int
		want  string
	}{
		"the key kept": {key: "k", asked: 1, want: "a"},
		"another key":  {key: "other", asked: 2, want: "b"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: a is kept under k.
			dir := t.TempDir()
			asked := 0
			if _, err := inFile(dir)(keyOf("k"), counted("a", &asked))(); err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := inFile(dir)(keyOf(tt.key), counted("b", &asked))()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if asked != tt.asked || got != tt.want {
				t.Errorf("got %q after asking %d times, want %q after %d", got, asked, tt.want, tt.asked)
			}
		})
	}
}

func TestDirReplacesAnEntryItCannotRead(t *testing.T) {
	// Setup: an entry under k without the file its reader reads, built
	// again once.
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "k"), 0o755); err != nil {
		t.Fatal(err)
	}
	asked := 0
	if _, err := inFile(dir)(keyOf("k"), counted("b", &asked))(); err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := inFile(dir)(keyOf("k"), counted("c", &asked))()

	// Assert
	if err != nil || got != "b" || asked != 1 {
		t.Errorf("got %q, %v after asking %d times, want b, kept after asking once", got, err, asked)
	}
}

func TestDirThatCannotKeepGivesWhatTheSourceGave(t *testing.T) {
	// Setup: dir is a file, under which nothing can be kept.
	dir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(dir, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	asked := 0

	// Execute
	got, err := inFile(dir)(keyOf("k"), counted("a", &asked))()

	// Assert
	if err != nil || got != "a" {
		t.Errorf("got %q, %v, want a", got, err)
	}
}

func TestDirKeepsNothingTheSourceFailedToGive(t *testing.T) {
	// Setup
	dir := t.TempDir()
	failing := func() (string, error) { return "", errors.New("failed") }

	// Execute
	_, err := inFile(dir)(keyOf("k"), failing)()

	// Assert
	if err == nil {
		t.Error("want the source's error")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("kept %d entries, want none", len(entries))
	}
}

func TestNoneAsksTheSourceEachTime(t *testing.T) {
	// Setup
	asked := 0
	src := None(keyOf("k"), counted("a", &asked))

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

func TestStageLeavesNoDirectoryWhenWriteFails(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "entry")

	// Execute
	err := Stage(dir, func(string) error { return errors.New("failed") })

	// Assert
	if err == nil {
		t.Error("want the write's error")
	}
	if _, statErr := os.Stat(dir); statErr == nil {
		t.Error("the entry is there though it was not written")
	}
}
