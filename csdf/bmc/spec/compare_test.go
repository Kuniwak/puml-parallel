package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
)

func TestEqTellsValuesApartByKind(t *testing.T) {
	cases := []struct {
		name string
		a, b *value.Value
		want bool
	}{
		{"equal ints", Int(1), Int(1), true},
		{"1 and true", Int(1), True, false},
		{"1 and 1.0", Int(1), Float(1), false},
		{"sets built in two orders", SetOf(Int(1), Int(2)), SetOf(Int(2), Int(1)), true},
		{"null and a map", None, Dict(), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Eq(c.a, c.b); got != c.want {
				t.Errorf("Eq(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
			}
			if got := Ne(c.a, c.b); got == c.want {
				t.Errorf("Ne(%v, %v) = %v, want %v", c.a, c.b, got, !c.want)
			}
		})
	}
}

func TestCmpOrdersAsPythonDoes(t *testing.T) {
	cases := []struct {
		name string
		a, b *value.Value
		want int
	}{
		{"ints", Int(1), Int(2), -1},
		{"an int and a float", Int(2), Float(1.5), 1},
		{"an int and an equal float", Int(1), Float(1), 0},
		{"a truth value as an int", True, Int(2), -1},
		{"strings", Str("b"), Str("ab"), 1},
		{"tuples element by element", Tup(Int(1), Str("b")), Tup(Int(1), Str("c")), -1},
		{"a tuple before a longer one", Tup(Int(1)), Tup(Int(1), Int(0)), -1},
		{"equal tuples", Tup(Int(1), Str("a")), Tup(Int(1), Str("a")), 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Cmp(c.a, c.b); got != c.want {
				t.Errorf("Cmp(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
			}
		})
	}
}

func TestCmpRaisesWhatPythonDoesNotOrder(t *testing.T) {
	cases := []struct {
		name string
		a, b *value.Value
	}{
		{"an int and a string", Int(1), Str("1")},
		{"null and null", None, None},
		{"two sets", SetOf(Int(1)), SetOf(Int(2))},
		{"two maps", Dict(), Dict()},
		{"tuples whose elements are not ordered", Tup(Int(1)), Tup(Str("a"))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := raised(func() { Cmp(c.a, c.b) }); !IsKind(err, TypeError) {
				t.Errorf("Cmp(%v, %v) raised %v, want a TypeError", c.a, c.b, err)
			}
		})
	}
}

func TestLtLeGtGeAreCmp(t *testing.T) {
	a, b := Int(1), Float(2)
	if !Lt(a, b) || !Le(a, b) || Gt(a, b) || Ge(a, b) || !Le(a, a) || !Ge(a, a) || Lt(a, a) || Gt(a, a) {
		t.Errorf("Lt, Le, Gt or Ge disagree with Cmp(%v, %v) = -1", a, b)
	}
}
