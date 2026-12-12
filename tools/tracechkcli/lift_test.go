package tracechkcli_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncLiftsTheMarkersOfTheDiagram(t *testing.T) {
	trace := lifttest.Written(t, `{"version": 3, "steps": [{"event": "start"}, {"event": "stop"}, {"event": "start"}]}`)
	lifttest.CheckDisplayed(t, command(), glueEnv, func(path string) []string { return []string{path, trace} })
}
