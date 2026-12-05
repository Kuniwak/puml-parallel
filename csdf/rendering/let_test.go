package rendering

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

func TestLetInShiftsTheIndicesOfATermUnderABinder(t *testing.T) {
	// Setup
	x, n := clause.Free{Name: "x"}, clause.Free{Name: "n"}
	term := clause.Index{Map: n, Key: clause.Bound{Index: 0}}
	body := clause.Exists{Type: "T", Body: clause.And{Conjuncts: []clause.Formula{
		clause.Atom{Parts: []clause.Part{clause.Hole{Term: x}, clause.Text(" > "), clause.Hole{Term: clause.Bound{Index: 0}}}},
	}}}

	// Execute
	got := letIn(body, map[clause.Free]clause.Term{x: term})

	// Assert
	want := clause.Exists{Type: "T", Body: clause.And{Conjuncts: []clause.Formula{
		clause.Atom{Parts: []clause.Part{clause.Hole{Term: clause.Index{Map: n, Key: clause.Bound{Index: 1}}, Hint: "x"}, clause.Text(" > "), clause.Hole{Term: clause.Bound{Index: 0}}}},
	}}}
	if !clause.AlphaEqual(want, got) {
		t.Errorf("want %#v, got %#v", want, got)
	}
}
