package clause

import (
	"reflect"
	"testing"
)

func TestAndOfIsTheConjunctionOfTheFormulasGivenInTheirOrderAndTextAtomTheAtomOfOneText(t *testing.T) {
	// Execute
	got := AndOf(TextAtom("p"), TextAtom("q"))

	// Assert
	want := And{Conjuncts: []Formula{Atom{Parts: []Part{Text("p")}}, Atom{Parts: []Part{Text("q")}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
