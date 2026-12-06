//go:build !embedengine

package engineload

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/dircache"
)

func TestReleaseOfABinaryEmbeddingNoEngineBuildsIt(t *testing.T) {
	// Execute
	engine, err := Release(func() (web.Engine, error) { return web.Engine{Glue: []byte("built")}, nil })()

	// Assert
	if err != nil || string(engine.Glue) != "built" {
		t.Errorf("want the engine built, got %q, %v", engine.Glue, err)
	}
}

func TestOfWithoutAWorkingDirectoryFailsOnlyToBuild(t *testing.T) {
	// Setup
	file := filepath.Join(t.TempDir(), "engine.wasm")
	if err := os.WriteFile(file, []byte(wasmMagic), 0o644); err != nil {
		t.Fatal(err)
	}
	noWd := func() (string, error) { return "", errors.New("getwd: no such file or directory") }
	tests := map[string]struct {
		path     string
		wantFail bool
	}{
		"an engine given":    {path: file, wantFail: false},
		"an engine to build": {path: "", wantFail: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Of(tt.path, nil, noWd, dircache.None[web.Engine])()

			// Assert
			if failed := err != nil; failed != tt.wantFail {
				t.Errorf("error = %v, want one: %t", err, tt.wantFail)
			}
			if tt.wantFail && (err == nil || !strings.Contains(err.Error(), "working directory")) {
				t.Errorf("error = %v, want one about the working directory", err)
			}
		})
	}
}
