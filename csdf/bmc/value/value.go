package value

import "math"

// Kind is the kind of a value: values of two kinds are never equal.
type Kind uint8

const (
	KindBool Kind = iota
	KindInt
	KindFloat
)

// Value is an immutable value of the checker's model.
type Value struct {
	kind Kind
	num  uint64
}

// Bool is the truth value b.
func Bool(b bool) *Value {
	if b {
		return &Value{kind: KindBool, num: 1}
	}
	return &Value{kind: KindBool}
}

// Int is the integer i.
func Int(i int64) *Value { return &Value{kind: KindInt, num: uint64(i)} }

// Float is the float f, its zero unsigned: negative zero is zero
// (docs/CLAUSE_DESIGN.md, Literals).
func Float(f float64) *Value { return &Value{kind: KindFloat, num: math.Float64bits(f + 0.0)} }

// Equal says whether a and b are one value: of one kind, with equal parts.
func Equal(a, b *Value) bool {
	return a.kind == b.kind && a.num == b.num
}
