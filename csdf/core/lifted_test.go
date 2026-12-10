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

func TestLiftedOfDocIsTheLiftedLiftedDocOfWrites(t *testing.T) {
	// Setup
	atom := func(text string) clause.And {
		return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text(text)}}}}
	}
	want := core.Lifted{Clause: atom("p"), Conjuncts: []core.Conjunct{{Read: atom("p"), Shown: atom("P")}}}
	doc, err := core.LiftedDocOf(want)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := core.LiftedOfDoc(doc)

	// Assert
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}
