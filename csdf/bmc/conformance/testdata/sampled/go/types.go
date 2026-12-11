// Code of the types the checks data names.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
)

// CountValues is the values of the type Count.
func CountValues() checks.Domain {
	return checks.Sample(checks.Listed(Int(0), Int(1), Int(2)), checks.Listed(Int(5)))
}
