package compile

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// below is the guard atom Lt($_0, Int(3)).
var below = Atom{Wire: clause.AtomWire{Text: []string{"Lt(", ", Int(3))"}, Holes: []int{0}, Primed: []bool{false}}, Function: "Lt($_0, Int(3))"}

func TestBuildEvaluatorCompilesTheAtomsAskedOfThatAnswerOverAPipe(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	b.Target = Evaluator
	checks := []byte(`{"csdf-checks": 1, "types": {"JobSize": {"values": [1, 2, 3]}}}`)

	// Execute
	exe, err := b.BuildEvaluator(EvaluatorInputs{Atoms: []Atom{below}, Defs: []string{filepath.Join(example, "defs", "defs.go")}, Checks: checks})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe)
	cmd.Stdin = strings.NewReader(`{"op": "guard", "atom": {"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}, "values": [[1], [4]]}` + "\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"results":[true,false]}`+"\n" {
		t.Errorf("the evaluator answered %q", out)
	}
}

func TestBuildEvaluatorCompilesWithNoDefinitionsAndNoChecksData(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	b.Target = Evaluator

	// Execute
	exe, err := b.BuildEvaluator(EvaluatorInputs{Atoms: []Atom{below}})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Error(err)
	}
}
