//go:build embedscripts

package scriptload

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial"
)

// These tests run on what internal/buildscripts wrote before the build.

func TestReleaseOfABinaryEmbeddingScriptsIsThoseOfTheSourcesAskedFor(t *testing.T) {
	tests := map[string]struct {
		sources []fs.FS
		want    []string
		notWant string
	}{
		"a page":     {sources: []fs.FS{web.ScriptSources()}, want: web.ScriptNames(), notWant: "tutorial.js"},
		"a tutorial": {sources: tutorial.ScriptSources(), want: tutorial.ScriptNames()},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			scripts, err := Release(tt.sources, nil)()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			for _, script := range tt.want {
				if _, err := fs.Stat(scripts, script); err != nil {
					t.Errorf("no %s: %v", script, err)
				}
			}
			if _, err := fs.Stat(scripts, tt.notWant); tt.notWant != "" && err == nil {
				t.Errorf("the scripts hold %s", tt.notWant)
			}
		})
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
