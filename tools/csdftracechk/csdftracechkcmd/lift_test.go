package csdftracechkcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncLiftsTheMarkersOfTheDiagram(t *testing.T) {
	trace := lifttest.Written(t, "event\nstart\nstop\nstart\n")
	lifttest.Check(t, tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), func(path string) []string { return []string{path, trace} })
}
