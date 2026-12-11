package csdfreplcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncLiftsTheMarkersOfTheDiagram(t *testing.T) {
	lifttest.CheckDisplayed(t, tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), goGlueEnv, func(path string) []string { return []string{path} })
}
