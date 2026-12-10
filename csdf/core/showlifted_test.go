package core_test

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestShowingLiftedWritesAConjunctLiftedAsItsGlueWroteItAndTheRestByTheSpell(t *testing.T) {
	// Setup
	atom := func(text string) clause.Atom { return clause.Atom{Parts: []clause.Part{clause.Text(text)}} }
	one := func(f clause.Formula) clause.And { return clause.And{Conjuncts: []clause.Formula{f}} }
	read, made := atom("p"), atom("q")
	lift := func(f clause.And, _ core.Role, _ *core.Language) (core.Lifted, error) {
		return core.Lifted{Clause: f, Conjuncts: []core.Conjunct{{Read: one(read), Shown: one(atom("P as written"))}}}, nil
	}
	spell := func(f clause.And, _ core.Role, _ *core.Language) (clause.And, error) {
		return one(atom("rendered")), nil
	}
	lifting, spelling := core.ShowingLifted(lift, spell)
	if _, err := lifting(one(read), core.RoleGuard, nil); err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := spelling(clause.And{Conjuncts: []clause.Formula{read, made}}, core.RoleGuard, nil)

	// Assert
	want := clause.And{Conjuncts: []clause.Formula{atom("P as written"), atom("rendered")}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}
