// Package defs is the definitions the atoms of diagram.json use.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v13/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"
)

// Spare is how many more checkouts the member k of members may make.
func Spare(members, k *value.Value) *value.Value {
	return Sub(Int(3), Field(Index(members, k), "checkouts"))
}

// Settled is whether the member k of members has checked out nothing,
// read by Clear of its entry.
func Settled(members, k *value.Value) *value.Value {
	return Clear(Index(members, k))
}

// Clear is whether the member r has a count of checkouts, and it is 0.
func Clear(r *value.Value) *value.Value {
	return Bool(In(Str("checkouts"), r) && Eq(Field(r, "checkouts"), Int(0)))
}
