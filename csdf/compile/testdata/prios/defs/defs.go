// Package defs gives the types, the input function and the invariant of
// PRIOS.puml that its checks data (checks.json) names.
package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// N is the values of the counter n.
func N() checks.Domain {
	return checks.Listed(Int(0), Int(1), Int(2), Int(3), Int(4), Int(5), Int(6), Int(7))
}

// Prio is the priorities.
func Prio() checks.Domain { return checks.Listed(Int(0), Int(1)) }

// Lane is the lanes.
func Lane() checks.Domain { return checks.Listed(Str("a"), Str("b"), Str("c")) }

// Jobs is the job after n, of each priority: none after 4.
func Jobs(n, load *value.Value) *value.Value {
	if Ge(n, Int(4)) {
		return Tup()
	}
	return Each(TypeValues("Prio"), func(p *value.Value) *value.Value { return Tup(Add(n, Int(1)), p) })
}

// LoadWithinThree is the invariant load <= 3.
func LoadWithinThree(load *value.Value) bool { return Le(load, Int(3)) }
