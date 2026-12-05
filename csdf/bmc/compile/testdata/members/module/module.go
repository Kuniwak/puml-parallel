// Package module is the checks module of diagram.json, the diagram of
// csdf/bmc/explore/testdata/promote/MEMBERS.puml with its atoms written in Go: the IDs
// are a sample of the members, m1 to m3, and m4 is one more; no clause
// tells two members apart by their IDs.
package module

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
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
