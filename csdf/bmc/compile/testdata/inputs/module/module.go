// Package module is the checks module of INPUTS.puml.
package module

import (
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v11/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
)

// Module gives the tables of the checks module.
func Module() checks.Module {
	return checks.Module{
		Types: map[string]checks.Domain{
			"N":    checks.Listed(Int(0), Int(1), Int(2), Int(3), Int(4), Int(5), Int(6), Int(7)),
			"Prio": checks.Listed(Int(0), Int(1)),
			"Lane": checks.Listed(Str("a"), Str("b"), Str("c")),
		},
		Invariants: []checks.Invariant{
			{Name: "load <= 3", Reads: []string{"load"}, Holds: func(b glue.Binding) bool { return Le(b["load"], Int(3)) }},
		},
	}
}
