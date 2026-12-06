package csdffailurechkcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncLiftsTheMarkersOfTheDiagram(t *testing.T) {
	failures := lifttest.Written(t, "event\trefuse\nstart\tstart\nstop\tstop\n")
	lifttest.Check(t, tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), func(path string) []string { return []string{path, failures} })
}
