// Code of the types the checks data names.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
)

// NValues is the values of the type N.
func NValues() checks.Domain {
	return checks.Listed(Int(0), Int(1), Int(2), Int(3), Int(4), Int(5), Int(6), Int(7))
}

// PrioValues is the values of the type Prio.
func PrioValues() checks.Domain { return checks.Listed(Int(0), Int(1)) }

// LaneValues is the values of the type Lane.
func LaneValues() checks.Domain { return checks.Listed(Str("a"), Str("b"), Str("c")) }
