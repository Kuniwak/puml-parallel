package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"
)

func TestSortedOrdersByAKeyStably(t *testing.T) {
	second := func(x *value.Value) *value.Value { return Index(x, Int(1)) }
	pairs := Tup(Tup(Str("a"), Int(2)), Tup(Str("b"), Int(1)), Tup(Str("c"), Int(2)))
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"by the elements", Sort(SetOf(Int(3), Int(1), Int(2)), false), Tup(Int(1), Int(2), Int(3))},
		{"the keys of a map", Sort(Dict(Str("b"), Int(0), Str("a"), Int(0)), false), Tup(Str("a"), Str("b"))},
		{"reversed", Sort(Tup(Int(1), Int(3), Int(2)), true), Tup(Int(3), Int(2), Int(1))},
		{"by a key, equals in order", Sorted(pairs, second, false), Tup(Tup(Str("b"), Int(1)), Tup(Str("a"), Int(2)), Tup(Str("c"), Int(2)))},
		{"reversed, equals in order", Sorted(pairs, second, true), Tup(Tup(Str("a"), Int(2)), Tup(Str("c"), Int(2)), Tup(Str("b"), Int(1)))},
		{"by a tuple key", Sorted(pairs, func(x *value.Value) *value.Value { return Tup(Neg(second(x)), Index(x, Int(0))) }, false),
			Tup(Tup(Str("a"), Int(2)), Tup(Str("c"), Int(2)), Tup(Str("b"), Int(1)))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
	for name, f := range map[string]func(){
		"Sort of an int and a string": func() { Sort(Tup(Int(1), Str("a")), false) },
		"Sorted by no key":            func() { Sorted(Tup(Int(1)), nil, false) },
	} {
		if err := raised(f); !IsKind(err, TypeError) {
			t.Errorf("%s raised %v, want a TypeError", name, err)
		}
	}
}

func TestSliceIsPythonsSlice(t *testing.T) {
	xs := Tup(Int(0), Int(1), Int(2), Int(3))
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"a part", Slice(xs, 1, 3), Tup(Int(1), Int(2))},
		{"the first ones", Slice(xs, 0, 2), Tup(Int(0), Int(1))},
		{"to the end", Slice(xs, 2, End), Tup(Int(2), Int(3))},
		{"from the end", Slice(xs, -2, End), Tup(Int(2), Int(3))},
		{"all but the last", Slice(xs, 0, -1), Tup(Int(0), Int(1), Int(2))},
		{"beyond the end", Slice(xs, 3, 10), Tup(Int(3))},
		{"before the start", Slice(xs, -10, 1), Tup(Int(0))},
		{"empty", Slice(xs, 3, 1), Tup()},
		{"a string", Slice(Str("abcd"), 1, -1), Str("bc")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
	if err := raised(func() { Slice(SetOf(), 0, 1) }); !IsKind(err, TypeError) {
		t.Errorf("Slice of a set raised %v, want a TypeError", err)
	}
}
