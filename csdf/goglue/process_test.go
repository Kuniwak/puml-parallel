package goglue

import (
	"os"
	"os/exec"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

func TestProcessStartsTheEvaluatorBuiltAndAsksItOverAPipe(t *testing.T) {
	// Setup
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	b := compile.Builder{Go: goCmd, Cache: t.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ(), Target: compile.Evaluator}
	atom := clause.AtomWire{Text: []string{"Lt(", ", Int(3))"}, Holes: []int{0}, Primed: []bool{false}}

	// Execute
	e, err := Process(t.Context(), b, os.Stderr)(compile.EvaluatorInputs{Atoms: []compile.Atom{{Wire: atom}}, Checks: compile.NoChecks})
	if err != nil {
		t.Fatal(err)
	}
	first, err1 := e.Ask([]byte(`{"op": "guard", "atom": {"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}, "values": [[1]]}`))
	second, err2 := e.Ask([]byte(`{"op": "guard", "atom": {"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}, "values": [[4]]}`))
	errClose := e.Close()

	// Assert
	if err1 != nil || err2 != nil || errClose != nil {
		t.Fatal(err1, err2, errClose)
	}
	if string(first) != `{"results":[true]}` || string(second) != `{"results":[false]}` {
		t.Errorf("answered %s and %s", first, second)
	}
}
