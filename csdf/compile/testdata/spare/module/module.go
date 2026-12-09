// Package module is the checks module of diagram.json, the diagram of
// csdf/bmc/explore/testdata/promote/MEMBERS.puml with its atoms written in Go and CLOSE
// guarded further by the least of a member's checkouts and what Spare
// counts of it, min ordering counts, not IDs; and by a function of the
// environment over the whole map of members, which counts them.
package module

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Module gives the tables of the checks module.
func Module() checks.Module {
	return checks.Module{
		Types: map[string]checks.Domain{
			"MemberId":      checks.Sample(checks.Listed(Str("m1"), Str("m2"), Str("m3")), checks.Listed(Str("m4"))),
			"SuspendReason": checks.Listed(Str("延滞"), Str("規約違反")),
		},
		Symmetric: []string{"MemberId"},
		Environment: map[string]checks.Given{
			"$_0 が混んでいない": checks.Decide(func(args ...*value.Value) bool { return Len(args[0]) < 3 }),
		},
	}
}
