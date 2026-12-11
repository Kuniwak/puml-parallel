// Package defs names the atoms of the diagram of the case: each reads the
// names of its parameters.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Zero is that n is 0.
func Zero(n *value.Value) bool { return Eq(n, Int(0)) }

// Unread is a leaf || never reaches: evaluating it panics.
func Unread(n *value.Value) bool { panic("Unread evaluated past ||") }
