//go:build !embedscripts

package scriptload

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestReleaseOfABinaryEmbeddingNoScriptsCompilesThem(t *testing.T) {
	// Setup
	compile := func() (fs.FS, error) { return fstest.MapFS{"compiled.js": {}}, nil }

	// Execute
	scripts, err := Release([]fs.FS{fstest.MapFS{}}, compile)()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(scripts, "compiled.js"); err != nil {
		t.Errorf("want the compiled scripts: %v", err)
	}
}

func TestOfABinaryEmbeddingNoScriptsIsWhatTheCacheGivesOfTheTsc(t *testing.T) {
	// Setup: a cache that gives its own scripts, recording it was asked.
	asked := false
	cache := func(key func() (string, error), src func() (fs.FS, error)) func() (fs.FS, error) {
		asked = key != nil && src != nil
		return func() (fs.FS, error) { return fstest.MapFS{"cached.js": {}}, nil }
	}

	// Execute
	scripts, err := Of([]string{"tsc"}, cache, fstest.MapFS{})()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(scripts, "cached.js"); err != nil || !asked {
		t.Errorf("want the scripts of the cache, asked of the key and the compiling of the tsc (asked: %t): %v", asked, err)
	}
}
