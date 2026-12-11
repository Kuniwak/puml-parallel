// Package defs is the definitions the atoms of diagram.json use: the
// diagram of csdf/bmc/explore/testdata/promote/MEMBERS.puml with CLOSE
// guarded further by the least of a member's checkouts and what Spare
// counts of it, min ordering counts, not IDs; and by a function of the
// environment over the whole map of members, which counts them.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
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

// NotCrowded is whether fewer than 3 members are in members.
func NotCrowded(members *value.Value) bool { return Len(members) < 3 }
