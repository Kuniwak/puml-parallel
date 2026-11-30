package spec

import (
	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// Index is c[k]: the value of the key k in the map c, or in the fields of
// the instance c, a key c does not have, told apart by kind, a KeyError; the
// element of the tuple c, or the character of the string c, at the integer
// k, counted from the end when negative, an index out of it a ValueError.
// Any other c or k is a TypeError.
func Index(c, k *value.Value) *value.Value {
	switch c.Kind() {
	case value.KindTuple, value.KindString:
		elems := sequence(c, "Index")
		i := goInt(k, "Index")
		if i < 0 {
			i += len(elems)
		}
		if i < 0 || i >= len(elems) {
			throw(ValueError, "Index: %v is out of %v", k, c)
		}
		return elems[i]
	}
	m := entries(c, "Index")
	v, ok := m.Get(k)
	if !ok {
		throw(KeyError, "%v has no key %v", c, k)
	}
	return v
}

// Field is r[name]: Index of the string name, a field of a record or of
// an instance.
func Field(r *value.Value, name string) *value.Value { return Index(r, value.String(name)) }

// Lookup is the value of the key k in the map or instance c, and whether c
// has k: a key c has not is false, apart from a key whose value is null.
func Lookup(c, k *value.Value) (*value.Value, bool) {
	return entries(c, "Lookup").Get(k)
}

// Get is c.get(k, d): the value of the key k in the map or instance c, or d
// when c has not k.
func Get(c, k, d *value.Value) *value.Value {
	if v, ok := Lookup(c, k); ok {
		return v
	}
	return d
}

// entries is the map of c, a map or an instance (its fields), for the
// reader what; any other c is a TypeError.
func entries(c *value.Value, what string) *value.Value {
	switch c.Kind() {
	case value.KindMap:
		return c
	case value.KindRec:
		return c.Fields()
	}
	throw(TypeError, "%s reads a map or an instance, not the %v %v", what, c.Kind(), c)
	return nil
}

// sequence is the elements of the tuple c, or the characters of the string
// c, each a string, for the reader what; any other c is a TypeError.
func sequence(c *value.Value, what string) []*value.Value {
	switch c.Kind() {
	case value.KindTuple:
		out := make([]*value.Value, 0, c.Len())
		for e := range c.Elems() {
			out = append(out, e)
		}
		return out
	case value.KindString:
		var out []*value.Value
		for _, r := range c.Str() {
			out = append(out, value.String(string(r)))
		}
		return out
	}
	throw(TypeError, "%s reads a tuple or a string, not the %v %v", what, c.Kind(), c)
	return nil
}

// goInt is the integer v as an int, for the reader what: v of another kind
// is a TypeError, and one an int cannot hold a ValueError.
func goInt(v *value.Value, what string) int {
	if v.Kind() != value.KindInt {
		throw(TypeError, "%s reads an int, not the %v %v", what, v.Kind(), v)
	}
	b := v.BigInt()
	if !b.IsInt64() || int64(int(b.Int64())) != b.Int64() {
		throw(ValueError, "%s: %v is too large", what, v)
	}
	return int(b.Int64())
}
