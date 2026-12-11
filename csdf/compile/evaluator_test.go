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
	checks := []byte(`{"csdf-checks": 2, "types": {"JobSize": "JobSize"}}`)

	// Execute
	exe, err := b.BuildEvaluator(t.Context(), EvaluatorInputs{Atoms: []Atom{below}, Defs: []string{filepath.Join(example, "defs", "defs.go")}, Checks: checks})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe)
	cmd.Stdin = strings.NewReader(`{"op": "guard", "atom": {"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}, "values": [[1], [4]]}` + "\n" + `{"op": "checks"}` + "\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"results":[true,false]}` + "\n" + `{"types":{"JobSize":{"values":[1,2,3]}},"environment":{},"ghosts":[],"invariants":[]}` + "\n"; string(out) != want {
		t.Errorf("the evaluator answered %q, want %q", out, want)
	}
}

func TestBuildEvaluatorAndEmitRefuseChecksDataTheyCannotUse(t *testing.T) {
	cases := map[string]struct {
		call func(b Builder) error
		want string
	}{
		"BuildEvaluator of no checks data": {func(b Builder) error { _, err := b.BuildEvaluator(t.Context(), EvaluatorInputs{}); return err }, "no checks data"},
		"Emit of no checks data":           {func(b Builder) error { _, err := b.Emit(t.Context(), EmitInputs{Diagram: []byte(`{}`)}); return err }, "no checks data"},
		"Emit of the checks data naming a function the definitions do not define": {func(b Builder) error {
			_, err := b.Emit(t.Context(), EmitInputs{Diagram: []byte(`{}`), Checks: []byte(`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "p", "holds": "Nowhere"}]}`)})
			return err
		}, "Nowhere"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			b := Builder{ModulePath: "example.org/m", Sources: os.DirFS(t.TempDir())}

			// Execute
			err := c.call(b)

			// Verify
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one saying %q", err, c.want)
			}
		})
	}
}

func TestBuildEvaluatorCompilesWithNoDefinitionsAndNoChecksData(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	b.Target = Evaluator

	// Execute
	exe, err := b.BuildEvaluator(t.Context(), EvaluatorInputs{Atoms: []Atom{below}, Checks: NoChecks})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Error(err)
	}
}

func TestBuildEvaluatorCompilesTheNextStateFunctionsAskedOfThatAnswerTransform(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	b.Target = Evaluator
	step := Atom{Wire: clause.AtomWire{Text: []string{`Tup(Dict(Str("n"), Add(`, `, Int(1))))`}, Holes: []int{0}, Primed: []bool{false}}, Transform: true}

	// Execute
	exe, err := b.BuildEvaluator(t.Context(), EvaluatorInputs{Atoms: []Atom{step}, Checks: NoChecks})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe)
	cmd.Stdin = strings.NewReader(`{"op": "transform", "post": {"text": ["Tup(Dict(Str(\"n\"), Add(", ", Int(1))))"], "holes": [0], "primed": [false]}, "values": [[1], [4]]}` + "\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"results":[[{"n":2}],[{"n":5}]]}`+"\n" {
		t.Errorf("the evaluator answered %q", out)
	}
}
