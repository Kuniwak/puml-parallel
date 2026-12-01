package spec

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
)

func TestSetAlgebra(t *testing.T) {
	a, b := SetOf(Int(1), Int(2)), SetOf(Int(2), Int(3), True)
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"Union", Union(a, b), SetOf(Int(1), Int(2), Int(3), True)},
		{"Intersect", Intersect(a, b), SetOf(Int(2))},
		{"Intersect tells true from 1", Intersect(SetOf(Int(1)), SetOf(True)), SetOf()},
		{"Minus", Minus(a, b), SetOf(Int(1))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestSubsetIsPythonsLessOrEqualOfSets(t *testing.T) {
	cases := []struct {
		name string
		a, b *value.Value
		want bool
	}{
		{"a part", SetOf(Int(1)), SetOf(Int(1), Int(2)), true},
		{"itself", SetOf(Int(1)), SetOf(Int(1)), true},
		{"the empty set", SetOf(), SetOf(Int(1)), true},
		{"not a part", SetOf(Int(3)), SetOf(Int(1), Int(2)), false},
		{"true is not 1", SetOf(True), SetOf(Int(1)), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Subset(c.a, c.b); got != c.want {
				t.Errorf("Subset(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
			}
		})
	}
}

func TestSetAlgebraReadsSetsAlone(t *testing.T) {
	for name, f := range map[string]func(){
		"Union of a tuple":   func() { Union(Tup(), SetOf()) },
		"Intersect of a map": func() { Intersect(SetOf(), Dict()) },
		"Minus of a string":  func() { Minus(Str("a"), SetOf()) },
		"Subset of a tuple":  func() { Subset(Tup(), SetOf()) },
	} {
		if err := raised(f); !IsKind(err, TypeError) {
			t.Errorf("%s raised %v, want a TypeError", name, err)
		}
	}
}

func TestTheSetAlgebraBuildsSetsInPythonsOrder(t *testing.T) {
	a, b := SetOf(Int(3), Int(1), Int(2)), SetOf(Int(2), Int(4), Int(3))
	cases := []struct {
		name string
		got  *value.Value
		want []*value.Value
	}{
		{"a | b: a's, then b's", Union(a, b), []*value.Value{Int(3), Int(1), Int(2), Int(4)}},
		{"a & b: in b's order", Intersect(a, b), []*value.Value{Int(2), Int(3)}},
		{"a - b: in a's order", Minus(a, b), []*value.Value{Int(1)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Iter(c.got); !slices.EqualFunc(got, c.want, value.Equal) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
