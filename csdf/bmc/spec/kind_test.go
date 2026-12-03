package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"
)

func TestKindTestsTellTheKindOfAValue(t *testing.T) {
	tests := map[string]func(*value.Value) bool{
		"IsNone": IsNone, "IsBool": IsBool, "IsInt": IsInt, "IsFloat": IsFloat, "IsStr": IsStr,
		"IsTuple": IsTuple, "IsSet": IsSet, "IsMap": IsMap, "IsInstance": IsInstance,
	}
	cases := []struct {
		v    *value.Value
		test string
	}{
		{None, "IsNone"}, {True, "IsBool"}, {Int(1), "IsInt"}, {Float(1), "IsFloat"}, {Str("a"), "IsStr"},
		{Tup(), "IsTuple"}, {SetOf(), "IsSet"}, {Dict(), "IsMap"}, {value.Rec("s0", Dict()), "IsInstance"},
	}
	for _, c := range cases {
		for name, test := range tests {
			if got := test(c.v); got != (name == c.test) {
				t.Errorf("%s(%v) = %v", name, c.v, got)
			}
		}
	}
}

func TestTruthyIsPythonsTruth(t *testing.T) {
	cases := []struct {
		v    *value.Value
		want bool
	}{
		{None, false}, {False, false}, {True, true}, {Int(0), false}, {Int(-1), true}, {Float(0), false},
		{Str(""), false}, {Str("a"), true}, {Tup(), false}, {Tup(None), true}, {SetOf(), false},
		{Dict(), false}, {Dict(Int(1), Int(1)), true}, {value.Rec("s0", Dict()), false},
		{value.Rec("s0", Dict(Str("n"), Int(0))), true},
	}
	for _, c := range cases {
		if got := Truthy(c.v); got != c.want {
			t.Errorf("Truthy(%v) = %v, want %v", c.v, got, c.want)
		}
	}
}

func TestTruthyRaisesOfAValueLeftOut(t *testing.T) {
	if err := raised(func() { Truthy(value.LeftOut) }); !IsKind(err, TypeError) {
		t.Errorf("Truthy(left out) raised %v, want a TypeError", err)
	}
}

func TestCondEvaluatesOnlyTheBranchItTakes(t *testing.T) {
	m := Dict(Str("a"), Int(1))
	read := func(k string) func() *value.Value { return func() *value.Value { return Field(m, k) } }
	if got := Cond(In(Str("b"), m), read("b"), func() *value.Value { return Int(0) }); !value.Equal(got, Int(0)) {
		t.Errorf("Cond took the branch it was not given: %v", got)
	}
	if got := Cond(In(Str("a"), m), read("a"), read("b")); !value.Equal(got, Int(1)) {
		t.Errorf("Cond = %v, want 1", got)
	}
}

func TestTextIsPythonsStr(t *testing.T) {
	cases := []struct {
		v    *value.Value
		want string
	}{
		{None, "None"}, {True, "True"}, {Int(-3), "-3"}, {Float(1), "1.0"}, {Float(0.1), "0.1"}, {Float(1e20), "1e+20"},
		{Str("a'b"), "a'b"}, {Tup(Int(1), Str("x")), "(1, 'x')"}, {Tup(Int(1)), "(1,)"},
		{SetOf(), "frozenset()"}, {SetOf(Int(1)), "frozenset({1})"}, {Dict(Str("k"), None), "{'k': None}"},
		{Tup(Str(`a"'`)), `('a"\'',)`},
	}
	for _, c := range cases {
		if got := Text(c.v); got != c.want {
			t.Errorf("Text(%v) = %s, want %s", c.v, got, c.want)
		}
	}
}
