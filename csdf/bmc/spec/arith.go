package spec

import (
	"math"
	"math/big"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// Add is a + b: the sum of two numbers, a float when either is one, a
// truth value read as 0 or 1; the concatenation of two strings or of two
// tuples. Any other pair is a TypeError.
func Add(a, b *value.Value) *value.Value {
	switch {
	case a.Kind() == value.KindString && b.Kind() == value.KindString:
		return value.String(a.Str() + b.Str())
	case a.Kind() == value.KindTuple && b.Kind() == value.KindTuple:
		return value.Tuple(append(sequence(a, "Add"), sequence(b, "Add")...)...)
	}
	return arith("Add", a, b, (*big.Int).Add, func(x, y float64) float64 { return x + y })
}

// Sub is a - b of two numbers.
func Sub(a, b *value.Value) *value.Value {
	return arith("Sub", a, b, (*big.Int).Sub, func(x, y float64) float64 { return x - y })
}

// Mul is a * b of two numbers.
func Mul(a, b *value.Value) *value.Value {
	return arith("Mul", a, b, (*big.Int).Mul, func(x, y float64) float64 { return x * y })
}

// Div is a / b of two numbers, always a float; b zero is a ValueError.
func Div(a, b *value.Value) *value.Value {
	x, y := float(a, "Div"), float(b, "Div")
	if y == 0 {
		throw(ValueError, "Div: %v / %v divides by zero", a, b)
	}
	return Float(x / y)
}

// FloorDiv is a // b of two numbers: the quotient rounded down, a float
// when either is one; b zero is a ValueError.
func FloorDiv(a, b *value.Value) *value.Value {
	return divmod("FloorDiv", a, b, func(x, y *big.Int) *big.Int { q, _ := floorDivMod(x, y); return q },
		func(x, y float64) float64 { q, _ := floatDivMod(x, y); return q })
}

// Mod is a % b of two numbers: the remainder of FloorDiv, of the sign of
// b; b zero is a ValueError.
func Mod(a, b *value.Value) *value.Value {
	return divmod("Mod", a, b, func(x, y *big.Int) *big.Int { _, r := floorDivMod(x, y); return r },
		func(x, y float64) float64 { _, r := floatDivMod(x, y); return r })
}

// Neg is -a of a number.
func Neg(a *value.Value) *value.Value { return Sub(value.Int(0), mustNumber(a, "Neg")) }

// Abs is abs(a) of a number.
func Abs(a *value.Value) *value.Value {
	if Lt(mustNumber(a, "Abs"), value.Int(0)) {
		return Neg(a)
	}
	if a.Kind() == value.KindBool {
		return Add(a, value.Int(0))
	}
	return a
}

// arith applies onInts to two numbers that are ints or truth values, and
// onFloats to two numbers either of which is a float, for the operation
// what.
func arith(what string, a, b *value.Value, onInts func(z, x, y *big.Int) *big.Int, onFloats func(x, y float64) float64) *value.Value {
	mustNumber(a, what)
	mustNumber(b, what)
	if a.Kind() == value.KindFloat || b.Kind() == value.KindFloat {
		return Float(onFloats(float(a, what), float(b, what)))
	}
	return value.BigInt(onInts(new(big.Int), integer(a), integer(b)))
}

// divmod is arith for a division, b zero a ValueError.
func divmod(what string, a, b *value.Value, onInts func(x, y *big.Int) *big.Int, onFloats func(x, y float64) float64) *value.Value {
	mustNumber(a, what)
	if number(mustNumber(b, what)).Sign() == 0 {
		throw(ValueError, "%s: %v by %v divides by zero", what, a, b)
	}
	return arith(what, a, b, func(_, x, y *big.Int) *big.Int { return onInts(x, y) }, onFloats)
}

// floorDivMod is Python's divmod of two ints, y not zero.
func floorDivMod(x, y *big.Int) (*big.Int, *big.Int) {
	q, r := new(big.Int).QuoRem(x, y, new(big.Int))
	if r.Sign() != 0 && r.Sign() != y.Sign() {
		q.Sub(q, big.NewInt(1))
		r.Add(r, y)
	}
	return q, r
}

// floatDivMod is Python's divmod of two floats, y not zero
// (float_divmod of CPython).
func floatDivMod(x, y float64) (float64, float64) {
	mod := math.Mod(x, y)
	div := (x - mod) / y
	if mod != 0 {
		if (y < 0) != (mod < 0) {
			mod += y
			div -= 1
		}
	} else {
		mod = math.Copysign(0, y)
	}
	if div == 0 {
		return math.Copysign(0, x/y), mod
	}
	floor := math.Floor(div)
	if div-floor > 0.5 {
		floor += 1
	}
	return floor, mod
}

// mustNumber is v, a number, for the operation what; any other v is a
// TypeError.
func mustNumber(v *value.Value, what string) *value.Value {
	if !isNumber(v) {
		throw(TypeError, "%s reads numbers, not the %v %v", what, v.Kind(), v)
	}
	return v
}

// integer is the int or truth value v as an integer.
func integer(v *value.Value) *big.Int {
	if v.Kind() == value.KindBool {
		if v.Truth() {
			return big.NewInt(1)
		}
		return big.NewInt(0)
	}
	return v.BigInt()
}

// float is the number v as a float, for the operation what.
func float(v *value.Value, what string) float64 {
	f, _ := number(mustNumber(v, what)).Float64()
	return f
}
