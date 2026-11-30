package value

import (
	"math"
	"testing"
)

func TestEqualTellsOneTrueAndOnePointZeroApart(t *testing.T) {
	vs := []*Value{Int(1), Bool(true), Float(1.0)}
	for i, a := range vs {
		for j, b := range vs {
			if Equal(a, b) != (i == j) {
				t.Errorf("Equal(%v, %v) = %v, want %v", a, b, !(i == j), i == j)
			}
		}
	}
}

func TestEqualReadsNegativeZeroAsZero(t *testing.T) {
	if !Equal(Float(math.Copysign(0, -1)), Float(0)) {
		t.Error("-0.0 and 0.0 are two values, want one")
	}
}

func TestEqualComparesStringsByTheirText(t *testing.T) {
	if !Equal(String("a"), String("a")) || Equal(String("a"), String("b")) {
		t.Error("strings are not compared by their text")
	}
}

func TestEqualTellsNullAndLeftOutFromEveryOtherValue(t *testing.T) {
	vs := []*Value{Null, LeftOut, Bool(false), Int(0), Float(0), String("")}
	for i, a := range vs {
		for j, b := range vs {
			if Equal(a, b) != (i == j) {
				t.Errorf("Equal(%v, %v) = %v", a, b, !(i == j))
			}
		}
	}
}
