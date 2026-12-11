// Code of the types the checks data names.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
)

// NValues is the values of the type N.
func NValues() checks.Domain { return checks.Listed(Int(0), Int(1), Int(2), Int(3)) }

// JobValues is the values of the type Job.
func JobValues() checks.Domain { return checks.Listed(Iter(Range(0, 1000))...) }

// KValues is the values of the type K.
func KValues() checks.Domain { return checks.Listed(Str("k1"), Str("k2")) }
