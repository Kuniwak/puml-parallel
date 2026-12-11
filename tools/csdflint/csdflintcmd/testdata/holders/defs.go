// Package defs names the atoms of holders.puml and the functions the
// checks data names.
package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Other is that the holder l is not the holder h.
func Other(l, h *value.Value) bool { return !Eq(l, h) }

// First is that h is the holder l0, which tells the holders apart.
func First(h *value.Value) bool { return Eq(h, Str("l0")) }

// Held is that h is a holder, which tells none apart.
func Held(h *value.Value) bool { return Eq(h, h) }

// Holders are the values of the type L, the holders.
func Holders() checks.Domain { return checks.Listed(Str("l0"), Str("l1"), Str("l2")) }
