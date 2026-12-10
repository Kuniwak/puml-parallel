package rendering_test

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestLiftWithAnswersEachTopLevelConjunctReadAndAsItsGlueWritesIt(t *testing.T) {
	// Setup
	f, err := step2test.Clause(`csdfbuiltin.Eq($n', csdfbuiltin.Int(1)) && $n > 0`)
	if err != nil {
		t.Fatal(err)
	}
	l := gomarkers.Glue{}.Language()

	// Execute
	got, err := rendering.LiftWith(gomarkers.Glue{})(f, core.RolePost, &l)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Conjuncts) != 2 || len(got.Clause.Conjuncts) != 2 {
		t.Fatalf("lifted %+v; want two conjuncts", got)
	}
	wantShown := []string{"csdfbuiltin.Eq($n', csdfbuiltin.Int(1))", "$n > 0"}
	for i, c := range got.Conjuncts {
		if want := (clause.And{Conjuncts: got.Clause.Conjuncts[i : i+1]}); !reflect.DeepEqual(c.Read, want) {
			t.Errorf("conjunct %d reads %+v; want %+v", i, c.Read, want)
		}
		if shown, err := clause.Print(c.Shown); err != nil || shown != wantShown[i] {
			t.Errorf("conjunct %d is shown as %q, %v; want %q", i, shown, err, wantShown[i])
		}
	}
}

// overreachingGlue is the Go glue, but answers each conjunct of a lift
// reading an argument the atom does not have.
type overreachingGlue struct{ gomarkers.Glue }

func (g overreachingGlue) Lift(w clause.AtomWire, role core.Role, version string) (rendering.LiftAnswer, bool, error) {
	lifted, ok, err := g.Glue.Lift(w, role, version)
	for i := range lifted.Conjuncts {
		lifted.Conjuncts[i] = clause.AtomWire{Text: []string{"", ""}, Holes: []int{len(w.Primed)}, Primed: w.Primed}
	}
	return lifted, ok, err
}

func TestLiftWithRefusesAConjunctReadingAnArgumentTheAtomDoesNotHave(t *testing.T) {
	// Setup
	f, err := step2test.Clause(`csdfbuiltin.Eq($n', csdfbuiltin.Int(1))`)
	if err != nil {
		t.Fatal(err)
	}
	l := gomarkers.Glue{}.Language()

	// Execute
	_, err = rendering.LiftWith(overreachingGlue{})(f, core.RolePost, &l)

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}

// shortGlue is the Go glue, but answers a lift with its conjuncts but the
// last.
type shortGlue struct{ gomarkers.Glue }

func (g shortGlue) Lift(w clause.AtomWire, role core.Role, version string) (rendering.LiftAnswer, bool, error) {
	lifted, ok, err := g.Glue.Lift(w, role, version)
	if len(lifted.Conjuncts) > 0 {
		lifted.Conjuncts = lifted.Conjuncts[:len(lifted.Conjuncts)-1]
	}
	return lifted, ok, err
}

func TestLiftWithRefusesAGlueAnsweringOtherConjunctsThanItsFormHas(t *testing.T) {
	// Setup
	f, err := step2test.Clause(`csdfbuiltin.Eq($n', csdfbuiltin.Int(1)) && $n > 0`)
	if err != nil {
		t.Fatal(err)
	}
	l := gomarkers.Glue{}.Language()

	// Execute
	_, err = rendering.LiftWith(shortGlue{})(f, core.RolePost, &l)

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}
