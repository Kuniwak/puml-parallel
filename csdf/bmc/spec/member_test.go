package spec

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestIterGivesWhatPythonIteratesACollectionBy(t *testing.T) {
	cases := []struct {
		name string
		c    *value.Value
		want []*value.Value
	}{
		{"a map by its keys, in the order it was built", Dict(Str("b"), Int(1), Str("a"), Int(2)), []*value.Value{Str("b"), Str("a")}},
		{"an instance by the keys of its fields", value.Rec("s0", Dict(Str("n"), Int(1))), []*value.Value{Str("n")}},
		{"a set by its elements, in the order it was built", SetOf(Int(2), Int(1)), []*value.Value{Int(2), Int(1)}},
		{"a tuple in order", Tup(Int(2), Int(1)), []*value.Value{Int(2), Int(1)}},
		{"a string by its characters", Str("ab"), []*value.Value{Str("a"), Str("b")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Iter(c.c); !slices.EqualFunc(got, c.want, value.Equal) {
				t.Errorf("Iter(%v) = %v, want %v", c.c, got, c.want)
			}
		})
	}
	if err := raised(func() { Iter(Int(1)) }); !IsKind(err, TypeError) {
		t.Errorf("Iter(1) raised %v, want a TypeError", err)
	}
}

func TestInSaysWhetherAValueIsAKeyAnElementOrASubstring(t *testing.T) {
	cases := []struct {
		name string
		x, c *value.Value
		want bool
	}{
		{"a key of a map", Str("a"), Dict(Str("a"), Int(1)), true},
		{"a value of a map is no key", Int(1), Dict(Str("a"), Int(1)), false},
		{"a field of an instance", Str("n"), value.Rec("s0", Dict(Str("n"), Int(1))), true},
		{"an element of a set", Int(1), SetOf(Int(1)), true},
		{"true is not 1 in a set", True, SetOf(Int(1)), false},
		{"an element of a tuple", Str("b"), Tup(Str("a"), Str("b")), true},
		{"a substring", Str("bc"), Str("abcd"), true},
		{"not a substring", Str("db"), Str("abcd"), false},
		{"the empty string", Str(""), Str("a"), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := In(c.x, c.c); got != c.want {
				t.Errorf("In(%v, %v) = %v, want %v", c.x, c.c, got, c.want)
			}
		})
	}
	if err := raised(func() { In(Int(1), Str("1")) }); !IsKind(err, TypeError) {
		t.Errorf("In(1, \"1\") raised %v, want a TypeError", err)
	}
}
