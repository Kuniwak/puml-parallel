package rendering_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

func TestAtomOfIsTheAtomAnAtomFormHolds(t *testing.T) {
	atom := map[string]any{"text": []any{"F(", ")"}, "holes": []any{0}, "primed": []any{true}}
	tests := map[string]struct {
		form    forms.Form
		want    clause.AtomWire
		wantOK  bool
		wantErr bool
	}{
		"an atom form":         {forms.Of(forms.Atom, atom), clause.AtomWire{Text: []string{"F(", ")"}, Holes: []int{0}, Primed: []bool{true}}, true, false},
		"a form of no atom":    {forms.Form{"empty": []any{map[string]any{"arg": 0}}}, clause.AtomWire{}, false, false},
		"an atom form of none": {forms.Of(forms.Atom, "F"), clause.AtomWire{}, false, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok, err := rendering.AtomOf(tt.form)

			// Assert
			if (err != nil) != tt.wantErr || ok != tt.wantOK || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AtomOf = %+v, %v, %v; want %+v, %v, an error %v", got, ok, err, tt.want, tt.wantOK, tt.wantErr)
			}
		})
	}
}

func TestConjunctAtomsAreTheConjunctsOfAFormEachAnInnerAtomAsItIsOrRendered(t *testing.T) {
	// Setup
	inner := clause.AtomWire{Text: []string{"G(", ")"}, Holes: []int{1}, Primed: []bool{true, false}}
	empty := forms.Form{"empty": []any{map[string]any{"arg": 0}}}
	form := forms.Form{"and": []any{empty, forms.Of(forms.Atom, map[string]any{"text": inner.Text, "holes": inner.Holes, "primed": inner.Primed})}}
	rendered := clause.AtomWire{Text: []string{"E(", ")"}, Holes: []int{0}}
	render := func(f forms.Form, role core.Role, primed []bool) (clause.AtomWire, error) {
		if !reflect.DeepEqual(f, empty) || role != core.RolePost {
			return clause.AtomWire{}, errors.New("rendered what is no conjunct to render")
		}
		return clause.AtomWire{Text: rendered.Text, Holes: rendered.Holes, Primed: primed}, nil
	}

	// Execute
	got, err := rendering.ConjunctAtoms(render, form, core.RolePost, []bool{true, false})

	// Assert
	want := []clause.AtomWire{{Text: rendered.Text, Holes: rendered.Holes, Primed: []bool{true, false}}, inner}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ConjunctAtoms = %+v, %v; want %+v", got, err, want)
	}
}
