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
			lifting, spelling := core.ShowingLifted(lift, spell)
			if _, err := lifting(clause.AndOf(read), core.RoleGuard, nil); err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := spelling(tt.spelled, core.RoleGuard, tt.recorded)

			// Assert
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}
