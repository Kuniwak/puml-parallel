package scriptload

import (
	"io/fs"
	"os"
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

func TestCachedAsksTheSourceOnlyForAKeyItHasNotKept(t *testing.T) {
	tests := map[string]struct {
		key   string
		asked int
		want  string
	}{
		"the key kept": {key: "k", asked: 1, want: "a.js"},
		"another key":  {key: "other", asked: 2, want: "b.js"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: a.js is kept under k.
			dir := t.TempDir()
			asked := 0
			if _, err := Cached(dir)(keyOf("k"), counted("a.js", &asked))(); err != nil {
				t.Fatal(err)
			}

			// Execute
			scripts, err := Cached(dir)(keyOf(tt.key), counted("b.js", &asked))()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if asked != tt.asked {
				t.Errorf("asked the source %d times, want %d", asked, tt.asked)
			}
			if _, err := fs.Stat(scripts, tt.want); err != nil {
				t.Errorf("want %s: %v", tt.want, err)
			}
		})
	}
}
