package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

func positive(x *value.Value) bool { return Gt(x, Int(0)) }

func TestAnyAllAndCountAskAPredicateOfEachElement(t *testing.T) {
	cases := []struct {
		name     string
		c        *value.Value
		any, all bool
		count    int
	}{
		{"a tuple of both", Tup(Int(1), Int(-1)), true, false, 1},
		{"a set of positives", SetOf(Int(1), Int(2)), true, true, 2},
		{"nothing", Tup(), false, true, 0},
		{"the keys of a map", Dict(Int(-1), Int(5)), false, false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Any(c.c, positive); got != c.any {
				t.Errorf("Any(%v) = %v, want %v", c.c, got, c.any)
			}
			if got := All(c.c, positive); got != c.all {
				t.Errorf("All(%v) = %v, want %v", c.c, got, c.all)
			}
			if got := Count(c.c, positive); got != c.count {
				t.Errorf("Count(%v) = %v, want %v", c.c, got, c.count)
			}
		})
	}
}

func TestEachAndWhereMakeTuples(t *testing.T) {
	double := func(x *value.Value) *value.Value { return Mul(x, Int(2)) }
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"Each of a tuple", Each(Tup(Int(1), Int(2)), double), Tup(Int(2), Int(4))},
		{"Each of the keys of a map", Each(Dict(Int(3), Str("x")), double), Tup(Int(6))},
		{"Where", Where(Tup(Int(1), Int(-1), Int(2)), positive), Tup(Int(1), Int(2))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestSumMinMaxAndLen(t *testing.T) {
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"Sum of ints", Sum(Tup(Int(1), Int(2), Int(3))), Int(6)},
		{"Sum of nothing", Sum(Tup()), Int(0)},
		{"Sum of an int and a float", Sum(Tup(Int(1), Float(0.5))), Float(1.5)},
		{"Min", Min(SetOf(Int(3), Int(1), Int(2))), Int(1)},
		{"Max", Max(Tup(Str("a"), Str("c"), Str("b"))), Str("c")},
		{"Min of tuples", Min(Tup(Tup(Int(1), Int(2)), Tup(Int(1), Int(1)))), Tup(Int(1), Int(1))},
		{"Max keeps the first of equals", Max(Tup(Int(1), Float(1))), Int(1)},
		{"Len of a map", Int(int64(Len(Dict(Int(1), Int(1), Int(2), Int(2))))), Int(2)},
		{"Len of a string", Int(int64(Len(Str("añ")))), Int(2)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
	for name, f := range map[string]func(){
		"Min of nothing": func() { Min(Tup()) },
		"Max of nothing": func() { Max(SetOf()) },
	} {
		if err := raised(f); !IsKind(err, ValueError) {
			t.Errorf("%s raised %v, want a ValueError", name, err)
		}
	}
}

func TestKeysValuesAndItemsOfAMap(t *testing.T) {
	m := Dict(Str("b"), Int(2), Str("a"), Int(1))
	r := value.Rec("s0", m)
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"Keys", Keys(m), Tup(Str("b"), Str("a"))},
		{"Values", Values(m), Tup(Int(2), Int(1))},
		{"Items", Items(m), Tup(Tup(Str("b"), Int(2)), Tup(Str("a"), Int(1)))},
		{"Values of an instance", Values(r), Tup(Int(2), Int(1))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}
