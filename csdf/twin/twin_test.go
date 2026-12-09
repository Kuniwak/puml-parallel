package twin

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
)

func parse(t *testing.T, tree string) compexpr.Expr {
	t.Helper()
	expr, err := compexpr.ParseExpr(strings.NewReader(tree))
	if err != nil {
		t.Fatal(err)
	}
	return expr
}

func TestPairTreeIsThePathOfTheTwinOfEachREFER(t *testing.T) {
	// Setup
	tree := parse(t, `{"op": "HIDE", "channels": ["c"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["c"], "procs": [{"op": "REFER", "path": "a.puml"}, {"op": "REFER", "path": "b.puml"}]}}`)
	goTree := parse(t, `{"op": "HIDE", "channels": ["c"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["c"], "procs": [{"op": "REFER", "path": "a_go.puml"}, {"op": "REFER", "path": "b_go.puml"}]}}`)

	// Execute
	pairs, err := PairTree(tree, map[string]compexpr.Expr{"go": goTree}, func(lang string) string { return "the " + lang + " twin tree" })

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]map[string]string{}
	for r, paths := range pairs {
		got[r.Path] = paths
	}
	want := map[string]map[string]string{"a.puml": {"go": "a_go.puml"}, "b.puml": {"go": "b_go.puml"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestPairTreeRefusesATreeOfAnotherShapeByTheNameGiven(t *testing.T) {
	// Setup
	tree := parse(t, `{"op": "INTERFACE_PARALLEL", "sync": ["tick"], "procs": [{"op": "REFER", "path": "a.puml"}]}`)
	other := parse(t, `{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "a.puml"}]}`)

	// Execute
	_, err := PairTree(tree, map[string]compexpr.Expr{"python": other}, func(lang string) string { return "the " + lang + " tree" })

	// Assert
	want := "the python tree is not the same tree: an INTERFACE_PARALLEL synchronises on tick here, on nothing in the python tree"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
