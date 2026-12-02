package spec

import "github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"

// None, True and False are null and the truth values.
var (
	None  = value.Null
	True  = value.Bool(true)
	False = value.Bool(false)
)

// Int is the integer i.
func Int(i int64) *value.Value { return value.Int(i) }

// Bool is the truth value b.
func Bool(b bool) *value.Value { return value.Bool(b) }

// Float is the float f; NaN and the infinities are no values, a
// ValueError.
func Float(f float64) *value.Value {
	v, err := value.Float(f)
	if err != nil {
		throw(ValueError, "%v", err)
	}
	return v
}

// SetOf is the set of elems, each kept once (frozenset of them).
func SetOf(elems ...*value.Value) *value.Value { return value.Set(elems...) }

// Range is range(lo, hi): the tuple of the integers from lo up to hi, hi
// left out.
func Range(lo, hi int64) *value.Value {
	var elems []*value.Value
	for i := lo; i < hi; i++ {
		elems = append(elems, value.Int(i))
	}
	return value.Tuple(elems...)
}

// Str is the string s.
func Str(s string) *value.Value { return value.String(s) }

// Tup is the tuple of elems, in order.
func Tup(elems ...*value.Value) *value.Value { return value.Tuple(elems...) }

// Dict is the map of the keys and values kvs alternates, k1, v1, k2, v2,
// ..., a key's value the last given for it (Python's dict literal). An odd
// number of kvs is a TypeError.
func Dict(kvs ...*value.Value) *value.Value {
	if len(kvs)%2 != 0 {
		throw(TypeError, "Dict is given %d values, not keys and values in pairs", len(kvs))
	}
	entries := make([]value.Entry, 0, len(kvs)/2)
	for i := 0; i < len(kvs); i += 2 {
		entries = append(entries, value.Entry{Key: kvs[i], Val: kvs[i+1]})
	}
	return value.Map(entries...)
}
