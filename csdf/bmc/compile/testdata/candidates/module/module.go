// Package module is the checks module of CANDIDATES.puml.
package module

import (
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v11/csdf/bmc/spec"
)

// Module gives the tables of the checks module.
func Module() checks.Module {
	return checks.Module{
		Types: map[string]checks.Domain{
			"B": checks.Listed(Str("b0"), Str("b1"), Str("b2"), Str("b3"), Str("b4")),
			"I": checks.Listed(Str("i0"), Str("i1"), Str("i2"), Str("i3"), Str("i4")),
		},
	}
}
