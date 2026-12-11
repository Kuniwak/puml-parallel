// Code of the types the checks data names.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
)

// LValues is the values of the type L.
func LValues() checks.Domain { return checks.Listed(Str("l0"), Str("l1"), Str("l2")) }
