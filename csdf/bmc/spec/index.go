package spec

import "github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"

// Index is c[k]: the value of the key k in the map c, or in the fields of
// the instance c. A key c does not have, told apart by kind, is Missing;
// any other c is a TypeError.
func Index(c, k *value.Value) *value.Value {
	m := entries(c, "Index")
	v, ok := m.Get(k)
	if !ok {
		throw(Missing, "%v has no key %v", c, k)
	}
	return v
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
