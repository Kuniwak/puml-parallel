// Code of the types the checks data names and of the initial values of its ghosts.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// JobSizeValues is the values of the type JobSize.
func JobSizeValues() checks.Domain { return checks.Listed(Int(1), Int(2), Int(3)) }

// RefillSizeValues is the values of the type RefillSize.
func RefillSizeValues() checks.Domain { return checks.Listed(Int(1), Int(2)) }

// Zero is the initial value of the ghosts.
func Zero() *value.Value { return Int(0) }
