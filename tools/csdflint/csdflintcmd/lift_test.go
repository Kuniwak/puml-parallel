package csdflintcmd_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflint/csdflintcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncLiftsTheMarkersOfTheDiagram(t *testing.T) {
	lifttest.Check(t, tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc()), goGlueEnv, func(path string) []string { return []string{path} })
}
