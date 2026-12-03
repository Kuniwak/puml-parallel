package spec

import (
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Iter is what Python iterates the collection c by: the keys of a map, or
// of the fields of an instance, in the order the map was built; the
// elements of a set, in the order it was built; of a tuple, in order; the
// characters of a string, each a string. Any other c is a TypeError.
func Iter(c *value.Value) []*value.Value {
	switch c.Kind() {
	case value.KindMap, value.KindRec, value.KindInstance:
		m := entries(c, "Iter")
		out := make([]*value.Value, 0, m.Len())
		for k := range m.InOrder() {
			out = append(out, k)
		}
		return out
	case value.KindSet:
		out := make([]*value.Value, 0, c.Len())
		for e := range c.Members() {
			out = append(out, e)
		}
		return out
	case value.KindTuple, value.KindString:
		return sequence(c, "Iter")
	}
	throw(TypeError, "Iter reads a map, an instance, a set, a tuple or a string, not the %v %v", c.Kind(), c)
	return nil
}

// In is x in c: whether x is a key of the map c, or of the fields of the
// instance c, or an element of the set or tuple c, told apart by kind; or
// whether the string x is a substring of the string c, x of another kind a
// TypeError.
func In(x, c *value.Value) bool {
	switch c.Kind() {
	case value.KindMap, value.KindRec, value.KindInstance:
		_, ok := entries(c, "In").Get(x)
		return ok
	case value.KindString:
		if x.Kind() != value.KindString {
			throw(TypeError, "In: a string holds strings, not the %v %v", x.Kind(), x)
		}
		return strings.Contains(c.Str(), x.Str())
	}
	for _, e := range Iter(c) {
		if value.Equal(e, x) {
			return true
		}
	}
	return false
}
