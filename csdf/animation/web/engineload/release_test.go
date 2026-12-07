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

func TestOfWithoutAWorkingDirectoryReadsAnEngineGiven(t *testing.T) {
	// Setup
	file := filepath.Join(t.TempDir(), "engine.wasm")
	if err := os.WriteFile(file, []byte(wasmMagic), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err := Of(file, nil, noWorkingDirectory, dircache.None[web.Engine])()

	// Assert
	if err != nil {
		t.Errorf("error = %v, want none", err)
	}
}

func TestOfWithoutAWorkingDirectoryFailsToBuild(t *testing.T) {
	// Execute
	_, err := Of("", nil, noWorkingDirectory, dircache.None[web.Engine])()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "working directory") {
		t.Errorf("error = %v, want one about the working directory", err)
	}
}

// noWorkingDirectory is a getwd for a process whose working directory is
// gone.
func noWorkingDirectory() (string, error) {
	return "", errors.New("getwd: no such file or directory")
}
