package conformance

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

// withoutValues is the JSON report r without the values of the states,
// whose columns a pass removing variables changes, and without what says
// which variables are left out or removed and which reductions were made,
// returned apart.
func withoutValues(t *testing.T, r string) (tree map[string]any, leftOut, removed any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r), &tree); err != nil {
		t.Fatalf("%v: %s", err, r)
	}
	var strip func(any)
	strip = func(x any) {
		switch x := x.(type) {
		case map[string]any:
			delete(x, "values")
			for _, v := range x {
				strip(v)
			}
		case []any:
			for _, v := range x {
				strip(v)
			}
		}
	}
	strip(tree)
	leftOut, removed = tree["left_out"], tree["removed"]
	delete(tree, "left_out")
	delete(tree, "removed")
	delete(tree, "reductions")
	return tree, leftOut, removed
}

// readsOf is what the functions the checks data of c names read, as its
// definitions say.
func readsOf(t *testing.T, c testCase) protocol.Checks {
	t.Helper()
	defs, err := filepath.Glob(filepath.Join(c.dir, "go", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := compile.DefsFunctions(defs)
	if err != nil {
		t.Fatal(err)
	}
	module, err := checks.ModuleOf(bytes.NewReader(c.checks), fs)
	if err != nil {
		t.Fatal(err)
	}
	reads, err := module.Glue()
	if err != nil {
		t.Fatal(err)
	}
	return reads
}

func TestTheEmittedModelOfTheConedDiagramFindsWhatThatOfTheDiagramFinds(t *testing.T) {
	goCmd := goCommand(t)
	for _, c := range cases(t) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			// Setup
			reads := readsOf(t, c)
			coned, err := explore.Coned(bytes.NewReader(c.diagram), reads)
			if err != nil {
				t.Fatal(err)
			}
			m, err := explore.Load(bytes.NewReader(c.diagram))
			if err != nil {
				t.Fatal(err)
			}
			leftOut, err := explore.LeftOut(m, reads)
			if err != nil {
				t.Fatal(err)
			}
			b := emittingBuilder(goCmd)
			want, _, _ := withoutValues(t, c.report)
			conedCase := c
			conedCase.diagram = coned
			dir, exe := emittedBuilt(t, b, conedCase)

			// Execute
			got, _, removed := withoutValues(t, ran(t, dir, exe, c.args...))
			// The cone merges states told apart only by what it removes.
			wantStates, okWant := want["states"].(float64)
			gotStates, okGot := got["states"].(float64)
			if !okWant || !okGot {
				t.Fatalf("a report has no number of states: the diagram %v, coned %v", want["states"], got["states"])
			}
			delete(want, "states")
			delete(got, "states")

			// Verify
			if gotStates > wantStates || (len(leftOut) == 0 && gotStates != wantStates) {
				t.Errorf("the coned diagram has %v states, the diagram %v, leaving out %v", gotStates, wantStates, leftOut)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("the coned diagram (-the diagram +coned):\n%s", diff)
			}
			names := make([]any, len(leftOut))
			for i, n := range leftOut {
				names[i] = n
			}
			if diff := cmp.Diff(map[string]any{explore.Annotation: names}, removed); diff != "" {
				t.Errorf("removed (-left out +removed):\n%s", diff)
			}
		})
	}
}
