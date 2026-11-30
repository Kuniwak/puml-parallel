package value

import (
	"math/big"
	"testing"
)

// float is the float f, for a test that gives a finite one.
func float(f float64) *Value {
	v, err := Float(f)
	if err != nil {
		panic(err)
	}
	return v
}

// bigText is the integer the decimal text spells.
func bigText(t *testing.T, text string) *big.Int {
	t.Helper()
	i, ok := new(big.Int).SetString(text, 10)
	if !ok {
		t.Fatalf("%s is not an integer", text)
	}
	return i
}

// str is a string value; e is a map entry of a string key.
func str(s string) *Value        { return String(s) }
func e(k string, v *Value) Entry { return Entry{String(k), v} }

// tupleOfHash is the tuple of elems with the hash h instead of its own: a
// seam for telling values of one hash apart.
func tupleOfHash(h uint64, elems ...*Value) *Value {
	return &Value{kind: KindTuple, elems: elems, hash: h}
}
