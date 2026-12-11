package tracechkcli_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncLiftsTheMarkersOfTheDiagram(t *testing.T) {
	trace := lifttest.Written(t, "csdf-trace\t2\nevent\nstart\nstop\nstart\n")
	lifttest.Check(t, command(), glueEnv, func(path string) []string { return []string{path, trace} })
}
