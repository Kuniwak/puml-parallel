//go:build embedscripts

package scriptload

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

// These tests run on what internal/buildscripts wrote before the build.

func TestReleaseOfABinaryEmbeddingScriptsIsThoseOfTheSourcesAskedFor(t *testing.T) {
	// Execute
	scripts, err := Release([]fs.FS{web.ScriptSources()}, nil)()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range web.ScriptNames() {
		if _, err := fs.Stat(scripts, name); err != nil {
			t.Errorf("no %s: %v", name, err)
		}
	}
	if _, err := fs.Stat(scripts, "tutorial.js"); err == nil {
		t.Error("the scripts of a page hold tutorial.js, a tutorial's")
	}
}

func TestReleaseOfABinaryEmbeddingNoScriptsOfTheSourcesIsAnError(t *testing.T) {
	// Execute
	_, err := Release([]fs.FS{fstest.MapFS{"a.ts": {}}}, nil)()

	// Assert
	if err == nil {
		t.Error("want an error for sources whose scripts are not embedded")
	}
}
