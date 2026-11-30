package value

import (
	"math"
	"math/big"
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

func TestBigIntIsTheIntWhenItFitsAMachineWord(t *testing.T) {
	if !Equal(BigInt(big.NewInt(-7)), Int(-7)) {
		t.Error("BigInt(-7) is not Int(-7)")
	}
}

func TestEqualComparesIntegersBeyondAMachineWordByTheirValue(t *testing.T) {
	a, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	b, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	c, _ := new(big.Int).SetString("123456789012345678901234567891", 10)
	if !Equal(BigInt(a), BigInt(b)) || Equal(BigInt(a), BigInt(c)) {
		t.Error("integers beyond a machine word are not compared by their value")
	}
}

func TestEqualComparesTuplesElementByElementInOrder(t *testing.T) {
	ab := Tuple(Int(1), String("b"))
	if !Equal(ab, Tuple(Int(1), String("b"))) {
		t.Error("equal tuples are two values")
	}
	for _, other := range []*Value{Tuple(String("b"), Int(1)), Tuple(Bool(true), String("b")), Tuple(Int(1)), Int(1)} {
		if Equal(ab, other) {
			t.Errorf("Equal(%v, %v) = true", ab, other)
		}
	}
}

func TestSetKeepsOneTrueAndOnePointZeroAsThreeElements(t *testing.T) {
	if n := Set(Int(1), Bool(true), Float(1)).Len(); n != 3 {
		t.Errorf("Len = %d, want 3", n)
	}
}

func TestSetKeepsEachElementOnce(t *testing.T) {
	if !Equal(Set(String("a"), String("a")), Set(String("a"))) {
		t.Error("{a, a} is not {a}")
	}
}

func TestEqualComparesSetsWhateverTheOrderOfTheirElements(t *testing.T) {
	if !Equal(Set(String("a"), String("b")), Set(String("b"), String("a"))) {
		t.Error("{a, b} is not {b, a}")
	}
	if Equal(Set(String("a")), Tuple(String("a"))) {
		t.Error("a set is a tuple")
	}
}

func TestCompareOrdersIntegersByTheirValueWhateverTheirSize(t *testing.T) {
	huge, _ := new(big.Int).SetString("100000000000000000000", 10)
	ordered := []*Value{BigInt(new(big.Int).Neg(huge)), Int(-1), Int(0), Int(2), BigInt(huge)}
	for i := 1; i < len(ordered); i++ {
		if Compare(ordered[i-1], ordered[i]) >= 0 || Compare(ordered[i], ordered[i-1]) <= 0 {
			t.Errorf("%v and %v are out of order", ordered[i-1], ordered[i])
		}
	}
}
