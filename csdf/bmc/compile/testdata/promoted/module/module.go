// Package module is the checks module of INPUTS.puml.
package module

import (
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v11/csdf/bmc/spec"
)

// Module gives the tables of the checks module.
func Module() checks.Module {
	return checks.Module{
		Types: map[string]checks.Domain{
			"N":   checks.Listed(Int(0), Int(1), Int(2), Int(3)),
			"Job": checks.Listed(Iter(Range(0, 1000))...),
			"K":   checks.Listed(Str("k1"), Str("k2")),
		},
	}
}
