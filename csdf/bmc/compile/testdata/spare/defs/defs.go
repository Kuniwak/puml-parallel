// Package defs is the definition the atoms of diagram.json use.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v11/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// Spare is how many more checkouts the member k of members may make.
func Spare(members, k *value.Value) *value.Value {
	return Sub(Int(3), Field(Index(members, k), "checkouts"))
}
