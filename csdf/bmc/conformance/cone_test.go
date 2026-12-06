package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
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
func readsOf(t *testing.T, c testCase) glue.Checks {
	t.Helper()
	defs, err := filepath.Glob(filepath.Join(c.dir, "go", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := compile.DefsFunctions(defs)
	if err != nil {
		t.Fatal(err)
	}
	data, err := checks.ReadData(c.checks)
	if err != nil {
		t.Fatal(err)
	}
	module, err := data.Module(fs)
	if err != nil {
		t.Fatal(err)
	}
	reads, err := module.Glue()
	if err != nil {
		t.Fatal(err)
	}
	return reads
}

func TestTheConedDiagramReportsWhatCsdfirbmcGoConeReports(t *testing.T) {
	goCmd := goCommand(t)
	for _, c := range cases(t) {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			coned, err := explore.Coned(c.diagram, readsOf(t, c))
			if err != nil {
				t.Fatal(err)
			}
			conedFile := filepath.Join(t.TempDir(), "coned.json")
			if err := os.WriteFile(conedFile, coned, 0o600); err != nil {
				t.Fatal(err)
			}
			build := func(diagram []byte, file string) string {
				b := compile.Builder{Go: goCmd, Cache: t.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
					Environ: os.Environ(), Target: compile.Native}
				exe, err := b.Build(compile.Inputs{Diagram: diagram, File: file,
					Defs: filepath.Join(c.dir, "go"), Module: filepath.Join(c.dir, "checks.json")})
				if err != nil {
					t.Fatal(err)
				}
				return exe
			}
			original := filepath.Join(c.dir, "diagram.json")
			want, leftOut, _ := withoutValues(t, ran(t, ".", build(c.diagram, original), append([]string{original, "--json", "--cone"}, c.args...)...))

			// Execute
			got, _, removed := withoutValues(t, ran(t, ".", build(coned, conedFile), append([]string{conedFile, "--json"}, c.args...)...))

			// Verify
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("the coned diagram (-csdfirbmc go --cone +coned):\n%s", diff)
			}
			if diff := cmp.Diff(map[string]any{explore.ConeAnnotation: leftOut}, removed); diff != "" {
				t.Errorf("removed (-left_out +removed):\n%s", diff)
			}
		})
	}
}
