// Code of the types the checks data names and of the initial values of its ghosts.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// CountValues is the values of the type Count.
func CountValues() checks.Domain { return checks.Listed(Int(0), Int(1), Int(2)) }

// Zero is the initial value of the ghosts.
func Zero() *value.Value { return Int(0) }
