package core_test

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestLiftedAsWrittenShowsEachConjunctAsItIsRead(t *testing.T) {
	// Setup
	a := clause.Atom{Parts: []clause.Part{clause.Text("p")}}
	b := clause.Atom{Parts: []clause.Part{clause.Text("q")}}
	c := clause.Atom{Parts: []clause.Part{clause.Text("r")}}
	f := clause.And{Conjuncts: []clause.Formula{a, clause.And{Conjuncts: []clause.Formula{b, c}}}}

	// Execute
	got := core.LiftedAsWritten(f)

	// Assert
	one := func(x clause.Formula) clause.And { return clause.And{Conjuncts: []clause.Formula{x}} }
	want := core.Lifted{Clause: f, Conjuncts: []core.Conjunct{{Read: one(a), Shown: one(a)}, {Read: one(b), Shown: one(b)}, {Read: one(c), Shown: one(c)}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
