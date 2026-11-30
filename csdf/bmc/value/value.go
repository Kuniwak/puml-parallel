package value

import (
	"math"
	"math/big"
)

// Kind is the kind of a value: values of two kinds are never equal.
type Kind uint8

const (
	KindNull Kind = iota
	KindBool
	KindInt
	KindFloat
	KindString
	KindLeftOut
)

// Value is an immutable value of the checker's model.
type Value struct {
	kind Kind
	num  uint64
	str  string
}

// Null is the value null.
var Null = &Value{kind: KindNull}

// LeftOut is the value the walk keeps for a variable the cone of influence
// leaves out: one value, whatever the variable held.
var LeftOut = &Value{kind: KindLeftOut}

// Bool is the truth value b.
func Bool(b bool) *Value {
	if b {
		return &Value{kind: KindBool, num: 1}
	}
	return &Value{kind: KindBool}
}

// Int is the integer i.
func Int(i int64) *Value { return &Value{kind: KindInt, num: uint64(i)} }

// BigInt is the integer i, of any size. One that fits an int64 is Int of
// it; a larger one is held as its decimal text, so that equal integers
// have equal parts.
func BigInt(i *big.Int) *Value {
	if i.IsInt64() {
		return Int(i.Int64())
	}
	return &Value{kind: KindInt, str: i.String()}
}

// Float is the float f, its zero unsigned: negative zero is zero
// (docs/CLAUSE_DESIGN.md, Literals).
func Float(f float64) *Value { return &Value{kind: KindFloat, num: math.Float64bits(f + 0.0)} }

// String is the string s.
func String(s string) *Value { return &Value{kind: KindString, str: s} }

// Equal says whether a and b are one value: of one kind, with equal parts.
func Equal(a, b *Value) bool {
	return a.kind == b.kind && a.num == b.num && a.str == b.str
}
