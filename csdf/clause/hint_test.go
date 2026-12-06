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

	// Execute
	got := AlphaEqual(hinted(), plain)

	// Assert
	if !got {
		t.Error("two atoms differing only in the hint of a hole are not α-equivalent")
	}
}

func TestHintedHintsEachHoleReadingAVariableItNamesByItsName(t *testing.T) {
	// Setup
	f := And{Conjuncts: []Formula{Atom{Parts: []Part{Hole{Term: post("x")}, Text(" > "), Hole{Term: pre("x")}, Text(" + "), Hole{Term: pre("y")}}}}}

	// Execute
	got := Hinted(f, func(v Free) bool { return v.Name == "x" })

	// Assert
	want := And{Conjuncts: []Formula{Atom{Parts: []Part{Hole{Term: post("x"), Hint: "x"}, Text(" > "), Hole{Term: pre("x"), Hint: "x"}, Text(" + "), Hole{Term: pre("y")}}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}
