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
