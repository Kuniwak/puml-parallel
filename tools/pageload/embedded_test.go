//go:build embedscripts

package pageload

import (
	"fmt"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
)

// This test runs on what internal/buildscripts wrote before the build.

func TestReleaseEmbedsTheScriptsOfEachSetOfEmbeddedSources(t *testing.T) {
	for i, sources := range EmbeddedSources() {
		t.Run(fmt.Sprintf("set %d", i), func(t *testing.T) {
			// Execute
			_, err := scriptload.Release(sources, nil)()

			// Assert
			if err != nil {
				t.Error(err)
			}
		})
	}
}
