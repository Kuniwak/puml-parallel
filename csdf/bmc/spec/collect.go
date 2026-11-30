package spec

import (
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// Any is any(p(x) for x in c): whether p holds of an element of the
// collection c (Iter), asked in order until it does.
func Any(c *value.Value, p func(x *value.Value) bool) bool {
	for _, x := range Iter(c) {
		if p(x) {
			return true
		}
	}
	return false
}

// All is all(p(x) for x in c): whether p holds of every element of the
// collection c, asked in order until it does not.
func All(c *value.Value, p func(x *value.Value) bool) bool {
	return !Any(c, func(x *value.Value) bool { return !p(x) })
}

// Count is sum(1 for x in c if p(x)): how many elements of the collection
// c p holds of.
func Count(c *value.Value, p func(x *value.Value) bool) int {
	n := 0
	for _, x := range Iter(c) {
		if p(x) {
			n++
		}
	}
	return n
}

// Each is tuple(f(x) for x in c): the tuple of f of each element of the
// collection c, in order.
func Each(c *value.Value, f func(x *value.Value) *value.Value) *value.Value {
	xs := Iter(c)
	out := make([]*value.Value, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return value.Tuple(out...)
}

// Where is tuple(x for x in c if p(x)): the tuple of the elements of the
// collection c p holds of, in order.
func Where(c *value.Value, p func(x *value.Value) bool) *value.Value {
	var out []*value.Value
	for _, x := range Iter(c) {
		if p(x) {
			out = append(out, x)
		}
	}
	return value.Tuple(out...)
}

// Sum is sum(c): the sum of the elements of the collection c by Add, from
// 0.
func Sum(c *value.Value) *value.Value {
	total := value.Int(0)
	for _, x := range Iter(c) {
		total = Add(total, x)
	}
	return total
}

// Min is min(c): the least element of the collection c by Cmp, the first
// of equals; nothing is a ValueError.
func Min(c *value.Value) *value.Value { return extreme("Min", c, -1) }

// Max is max(c): the greatest element of the collection c by Cmp, the
// first of equals; nothing is a ValueError.
func Max(c *value.Value) *value.Value { return extreme("Max", c, 1) }

// extreme is the first element of c that no later one is beyond in the
// direction sign, for the reader what.
func extreme(what string, c *value.Value, sign int) *value.Value {
	xs := Iter(c)
	if len(xs) == 0 {
		throw(ValueError, "%s of nothing: %v is empty", what, c)
	}
	best := xs[0]
	for _, x := range xs[1:] {
		if Cmp(x, best)*sign > 0 {
			best = x
		}
	}
	return best
}

// Len is len(c): the number of entries of a map, or of fields of an
// instance, of elements of a set or a tuple, of characters of a string.
func Len(c *value.Value) int {
	if c.Kind() == value.KindString {
		return utf8.RuneCountInString(c.Str())
	}
	return len(Iter(c))
}

// Keys is tuple(m): the keys of the map or instance m, in their order.
func Keys(m *value.Value) *value.Value {
	entries(m, "Keys")
	return value.Tuple(Iter(m)...)
}

// Values is tuple(m.values()): the values of the map or instance m, in the
// order of their keys.
func Values(m *value.Value) *value.Value {
	var out []*value.Value
	for _, v := range entries(m, "Values").Entries() {
		out = append(out, v)
	}
	return value.Tuple(out...)
}

// Items is tuple(m.items()): the pairs (key, value) of the map or instance
// m, in the order of their keys.
func Items(m *value.Value) *value.Value {
	var out []*value.Value
	for k, v := range entries(m, "Items").Entries() {
		out = append(out, value.Tuple(k, v))
	}
	return value.Tuple(out...)
}
