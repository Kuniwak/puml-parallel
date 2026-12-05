package clause

import (
	"reflect"
	"testing"
)

func hinted() Atom {
	return Atom{Parts: []Part{Hole{Term: Index{Map: pre("m"), Key: pre("k")}, Hint: "x"}, Text(" > 0")}}
}

func TestSubstituteKeepsTheHintOfAHole(t *testing.T) {
	// Execute
	got, err := Substitute(hinted(), pre("k"), pre("j"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := And{Conjuncts: []Formula{Atom{Parts: []Part{Hole{Term: Index{Map: pre("m"), Key: pre("j")}, Hint: "x"}, Text(" > 0")}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestAlphaEqualReadsNoHintOfAHole(t *testing.T) {
	// Setup
	plain := Atom{Parts: []Part{Hole{Term: Index{Map: pre("m"), Key: pre("k")}}, Text(" > 0")}}

	// Execute, Assert
	if !AlphaEqual(hinted(), plain) {
		t.Error("two atoms differing only in the hint of a hole are not α-equivalent")
	}
}
