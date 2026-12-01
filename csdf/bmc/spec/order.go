package spec

import (
	"math"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// Sort is tuple(sorted(c, reverse=reverse)): the elements of the
// collection c ordered by Cmp, from the greatest when reverse; equals stay
// in the order of c either way.
func Sort(c *value.Value, reverse bool) *value.Value {
	return sorted(Iter(c), func(x *value.Value) *value.Value { return x }, reverse)
}

// Sorted is tuple(sorted(c, key=key, reverse=reverse)): the elements of
// the collection c ordered by Cmp of key of each, from the greatest when
// reverse; equals stay in the order of c either way. A nil key is a
// TypeError: Sort orders by the elements themselves.
func Sorted(c *value.Value, key func(x *value.Value) *value.Value, reverse bool) *value.Value {
	if key == nil {
		throw(TypeError, "Sorted is given no key; Sort orders by the elements themselves")
	}
	return sorted(Iter(c), key, reverse)
}

// sorted is the tuple of xs ordered by Cmp of key of each, reversed when
// reverse, equals in the order of xs.
func sorted(xs []*value.Value, key func(x *value.Value) *value.Value, reverse bool) *value.Value {
	type keyed struct{ x, k *value.Value }
	ks := make([]keyed, len(xs))
	for i, x := range xs {
		ks[i] = keyed{x, key(x)}
	}
	sign := 1
	if reverse {
		sign = -1
	}
	slices.SortStableFunc(ks, func(a, b keyed) int { return sign * Cmp(a.k, b.k) })
	out := make([]*value.Value, len(ks))
	for i, k := range ks {
		out[i] = k.x
	}
	return value.Tuple(out...)
}

// End, as the end of a Slice, is the end of what is sliced.
const End = math.MaxInt

// Slice is c[lo:hi] of a tuple or a string: the part from lo up to hi, hi
// left out, each counted from the end when negative and clipped to c.
func Slice(c *value.Value, lo, hi int) *value.Value {
	elems := sequence(c, "Slice")
	n := len(elems)
	lo, hi = clip(lo, n), clip(hi, n)
	if hi < lo {
		hi = lo
	}
	part := elems[lo:hi]
	if c.Kind() == value.KindString {
		var b strings.Builder
		for _, ch := range part {
			b.WriteString(ch.Str())
		}
		return value.String(b.String())
	}
	return value.Tuple(part...)
}

// clip is the index i of a sequence of n elements, counted from the end
// when negative, within 0 and n.
func clip(i, n int) int {
	if i < 0 {
		i += n
	}
	return min(max(i, 0), n)
}
