package clause

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFlatPutsTheConjunctsOfANestedAndInItsPlace(t *testing.T) {
	// Setup
	a := Atom{Parts: []Part{Text("a")}}
	b := Atom{Parts: []Part{Text("b")}}
	c := Atom{Parts: []Part{Text("c")}}

	// Execute
	got := Flat(And{Conjuncts: []Formula{a, And{Conjuncts: []Formula{b, And{Conjuncts: []Formula{c}}}}}})

	// Assert
	if d := cmp.Diff([]Formula{a, b, c}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
