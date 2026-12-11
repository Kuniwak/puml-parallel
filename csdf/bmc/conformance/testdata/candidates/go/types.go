// Code of the types the checks data names.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
)

// BValues is the values of the type B.
func BValues() checks.Domain {
	return checks.Listed(Str("b0"), Str("b1"), Str("b2"), Str("b3"), Str("b4"))
}

// IValues is the values of the type I.
func IValues() checks.Domain {
	return checks.Listed(Str("i0"), Str("i1"), Str("i2"), Str("i3"), Str("i4"))
}
