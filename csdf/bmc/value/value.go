package value

import (
	"cmp"
	"math"
	"math/big"
	"slices"
	"strings"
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
	KindTuple
	KindSet
)

// Value is an immutable value of the checker's model.
type Value struct {
	kind  Kind
	num   uint64
	str   string
	elems []*Value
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

// Tuple is the tuple of elems, in order.
func Tuple(elems ...*Value) *Value { return &Value{kind: KindTuple, elems: elems} }

// Set is the set of elems, each kept once.
func Set(elems ...*Value) *Value {
	es := slices.Clone(elems)
	slices.SortFunc(es, Compare)
	return &Value{kind: KindSet, elems: slices.CompactFunc(es, Equal)}
}

// Len is the number of elements of a tuple or a set.
func (v *Value) Len() int { return len(v.elems) }

// Equal says whether a and b are one value: of one kind, with equal parts.
func Equal(a, b *Value) bool {
	if a.kind != b.kind || a.num != b.num || a.str != b.str || len(a.elems) != len(b.elems) {
		return false
	}
	for i, e := range a.elems {
		if !Equal(e, b.elems[i]) {
			return false
		}
	}
	return true
}

// Compare orders values totally, in an order that is the same in every
// run: by kind, then by content. It is 0 exactly when the values are
// Equal.
func Compare(a, b *Value) int {
	if c := cmp.Compare(a.kind, b.kind); c != 0 {
		return c
	}
	switch a.kind {
	case KindInt:
		return compareInts(a, b)
	case KindFloat:
		return cmp.Compare(math.Float64frombits(a.num), math.Float64frombits(b.num))
	case KindBool:
		return cmp.Compare(a.num, b.num)
	case KindString:
		return strings.Compare(a.str, b.str)
	}
	return slices.CompareFunc(a.elems, b.elems, Compare)
}

func compareInts(a, b *Value) int {
	if a.str == "" && b.str == "" {
		return cmp.Compare(int64(a.num), int64(b.num))
	}
	return a.bigInt().Cmp(b.bigInt())
}

// bigInt is the integer v as a big.Int.
func (v *Value) bigInt() *big.Int {
	if v.str == "" {
		return big.NewInt(int64(v.num))
	}
	i, _ := new(big.Int).SetString(v.str, 10)
	return i
}
