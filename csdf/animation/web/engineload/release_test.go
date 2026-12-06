//go:build !embedengine

package engineload

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

func TestReleaseOfABinaryEmbeddingNoEngineBuildsIt(t *testing.T) {
	// Execute
	engine, err := Release(func() (web.Engine, error) { return web.Engine{Glue: []byte("built")}, nil })()

	// Assert
	if err != nil || string(engine.Glue) != "built" {
		t.Errorf("want the engine built, got %q, %v", engine.Glue, err)
	}
}
