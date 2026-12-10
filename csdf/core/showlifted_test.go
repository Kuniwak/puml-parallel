package core_test

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestShowingLiftedWritesAConjunctLiftedAsItsGlueWroteItAndTheRestByTheSpell(t *testing.T) {
	// Setup: p lifted of a diagram recording no language, shown as SHOWN.
	read := clause.TextAtom("p")
	tests := map[string]struct {
		spelled  clause.And
		recorded *core.Language
		want     clause.And
	}{
		"a conjunct lifted, and one the tools made": {
			clause.AndOf(read, clause.TextAtom("q")), nil,
			clause.AndOf(clause.TextAtom("SHOWN"), clause.TextAtom("rendered")),
		},
		"a conjunct lifted, of a diagram recording another language": {
			clause.AndOf(read), &core.Language{},
			clause.AndOf(clause.TextAtom("rendered")),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			lift := func(f clause.And, _ core.Role, _ *core.Language) (core.Lifted, error) {
				return core.Lifted{Clause: f, Conjuncts: []core.Conjunct{{Read: clause.AndOf(read), Shown: clause.AndOf(clause.TextAtom("SHOWN"))}}}, nil
			}
			spell := func(clause.And, core.Role, *core.Language) (clause.And, error) {
				return clause.AndOf(clause.TextAtom("rendered")), nil
			}
			lifting, showing := core.ShowingLifted(lift, spell)
			if _, err := lifting(clause.AndOf(read), core.RoleGuard, nil); err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := core.Written(showing)(tt.spelled, core.RoleGuard, tt.recorded)

			// Assert
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}

func TestShowingLiftedShowsEachConjunctWithTheFormulasItReads(t *testing.T) {
	// Setup: p and q lifted as one conjunct shown as PQ; r made by the tools.
	p, q, r := clause.TextAtom("p"), clause.TextAtom("q"), clause.TextAtom("r")
	lift := func(f clause.And, _ core.Role, _ *core.Language) (core.Lifted, error) {
		return core.Lifted{Clause: f, Conjuncts: []core.Conjunct{{Read: clause.AndOf(p, q), Shown: clause.AndOf(clause.TextAtom("PQ"))}}}, nil
	}
	lifting, showing := core.ShowingLifted(lift, core.AsWritten)
	if _, err := lifting(clause.AndOf(p, q), core.RoleGuard, nil); err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := showing(clause.AndOf(p, q, r), core.RoleGuard, nil)

	// Assert
	want := []core.Conjunct{{Read: clause.AndOf(p, q), Shown: clause.AndOf(clause.TextAtom("PQ"))}, {Read: clause.AndOf(r), Shown: clause.AndOf(r)}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestShowingLiftedRefusesASpellWritingBackOtherThanOneConjunctForEach(t *testing.T) {
	// Setup
	lift := core.LiftReading(func(f clause.And, _ core.Role, _ *core.Language) (clause.And, error) { return f, nil })
	spell := func(clause.And, core.Role, *core.Language) (clause.And, error) {
		return clause.AndOf(clause.TextAtom("one")), nil
	}
	_, showing := core.ShowingLifted(lift, spell)

	// Execute
	_, err := showing(clause.AndOf(clause.TextAtom("p"), clause.TextAtom("q")), core.RoleGuard, nil)

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}
