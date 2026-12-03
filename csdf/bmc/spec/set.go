package spec

import "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"

// Union is a | b of two sets.
func Union(a, b *value.Value) *value.Value {
	return value.Set(append(set(a, "Union"), set(b, "Union")...)...)
}

// Intersect is a & b of two sets: the elements of b that a has, told
// apart by kind, in b's order, as Python builds it.
func Intersect(a, b *value.Value) *value.Value {
	set(a, "Intersect")
	return value.Set(filter(set(b, "Intersect"), func(x *value.Value) bool { return In(x, a) })...)
}

// Minus is a - b of two sets: the elements of a that b has not.
func Minus(a, b *value.Value) *value.Value {
	set(b, "Minus")
	return value.Set(filter(set(a, "Minus"), func(x *value.Value) bool { return !In(x, b) })...)
}

// Subset is a <= b of two sets: whether b has every element of a.
func Subset(a, b *value.Value) bool {
	set(b, "Subset")
	for _, x := range set(a, "Subset") {
		if !In(x, b) {
			return false
		}
	}
	return true
}

// set is the elements of the set s, for the reader what; any other s is a
// TypeError.
func set(s *value.Value, what string) []*value.Value {
	if s.Kind() != value.KindSet {
		throw(TypeError, "%s reads sets, not the %v %v", what, s.Kind(), s)
	}
	return Iter(s)
}

// filter is the xs p holds of, in order.
func filter(xs []*value.Value, p func(*value.Value) bool) []*value.Value {
	var out []*value.Value
	for _, x := range xs {
		if p(x) {
			out = append(out, x)
		}
	}
	return out
}
