package spec

import "github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"

// With is {**m, k1: v1, k2: v2, ...}: the map m, or the map of the fields
// of the instance m, with the keys and values kvs alternates, a key's value
// the last given for it. An odd number of kvs is a TypeError.
func With(m *value.Value, kvs ...*value.Value) *value.Value {
	return Merge(m, Dict(kvs...))
}

// Merge is {**a, **b}: the entries of the maps or instances a and b, a
// key's value b's when both have it.
func Merge(a, b *value.Value) *value.Value {
	out := entries(a, "Merge")
	for k, v := range entries(b, "Merge").InOrder() {
		out = out.Set(k, v)
	}
	return out
}

// Without is the map m, or the map of the fields of the instance m,
// without the key k.
func Without(m, k *value.Value) *value.Value { return entries(m, "Without").Without(k) }

// DictOf is {k: v for x in c}: the map of the key and value kv gives of
// each element of the collection c, a key's value the last given for it.
func DictOf(c *value.Value, kv func(x *value.Value) (*value.Value, *value.Value)) *value.Value {
	xs := Iter(c)
	pairs := make([]*value.Value, 0, 2*len(xs))
	for _, x := range xs {
		k, v := kv(x)
		pairs = append(pairs, k, v)
	}
	return Dict(pairs...)
}
