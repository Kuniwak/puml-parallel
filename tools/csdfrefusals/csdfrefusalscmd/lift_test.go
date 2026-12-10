package csdfrefusalscmd

import (
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncLiftsTheMarkersOfTheDiagram(t *testing.T) {
	// The failures go beside the diagram, so that two runs on two diagrams
	// list them alike once the diagrams' paths are taken out.
	lifttest.Check(t, tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), goGlueEnv, func(path string) []string {
		return []string{"-o", path + ".out", path, filepath.Join("testdata", "empty.tsv")}
	})
}
