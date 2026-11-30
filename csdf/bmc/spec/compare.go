package spec

import (
	"math/big"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// Eq is a == b as the checker compares values: of one kind as well as
// equal (value.Equal), so 1, true and 1.0 are three values, apart.
func Eq(a, b *value.Value) bool { return value.Equal(a, b) }

// Ne is a != b, not Eq.
func Ne(a, b *value.Value) bool { return !value.Equal(a, b) }

// Cmp is -1, 0 or 1 as a is below, equal to or above b in Python's order:
// numbers, truth values among them as 0 and 1, by their values; strings by
// their code points; tuples element by element, a prefix before the
// longer. Any other pair is a TypeError, as Python does not order it.
func Cmp(a, b *value.Value) int {
	if isNumber(a) && isNumber(b) {
		return number(a).Cmp(number(b))
	}
	switch {
	case a.Kind() == value.KindString && b.Kind() == value.KindString:
		return strings.Compare(a.Str(), b.Str())
	case a.Kind() == value.KindTuple && b.Kind() == value.KindTuple:
		for i := 0; i < a.Len() && i < b.Len(); i++ {
			if c := Cmp(a.Elem(i), b.Elem(i)); c != 0 {
				return c
			}
		}
		return min(max(a.Len()-b.Len(), -1), 1)
	}
	throw(TypeError, "the %v %v and the %v %v are not ordered", a.Kind(), a, b.Kind(), b)
	return 0
}

// Lt is a < b by Cmp.
func Lt(a, b *value.Value) bool { return Cmp(a, b) < 0 }

// Le is a <= b by Cmp.
func Le(a, b *value.Value) bool { return Cmp(a, b) <= 0 }

// Gt is a > b by Cmp.
func Gt(a, b *value.Value) bool { return Cmp(a, b) > 0 }

// Ge is a >= b by Cmp.
func Ge(a, b *value.Value) bool { return Cmp(a, b) >= 0 }

// isNumber says whether v is an int, a float or a truth value, which
// Python takes for a number.
func isNumber(v *value.Value) bool {
	switch v.Kind() {
	case value.KindInt, value.KindFloat, value.KindBool:
		return true
	}
	return false
}

// number is the number v exactly, a truth value as 0 or 1.
func number(v *value.Value) *big.Float {
	switch v.Kind() {
	case value.KindFloat:
		return big.NewFloat(v.Float64())
	case value.KindBool:
		if v.Truth() {
			return big.NewFloat(1)
		}
		return big.NewFloat(0)
	}
	return new(big.Float).SetInt(v.BigInt())
}
