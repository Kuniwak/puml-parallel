// Package module is the checks module of diagram.json, the diagram of
// examples/bmc/promote/MEMBERS.puml with its atoms written in Go and CLOSE
// guarded further by the least of a member's checkouts and what Spare
// counts of it: min orders counts, not IDs.
package module

import (
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v11/csdf/bmc/spec"
)

// Module gives the tables of the checks module.
func Module() checks.Module {
	return checks.Module{
		Types: map[string]checks.Domain{
			"MemberId":      checks.Sample(checks.Listed(Str("m1"), Str("m2"), Str("m3")), checks.Listed(Str("m4"))),
			"SuspendReason": checks.Listed(Str("延滞"), Str("規約違反")),
		},
		Symmetric: []string{"MemberId"},
	}
}
