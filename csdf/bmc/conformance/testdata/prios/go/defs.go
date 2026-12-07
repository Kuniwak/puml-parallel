// Package defs gives the input function of PRIOS.puml.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Jobs is the job after n, of each priority: none after 4.
func Jobs(n, load *value.Value) *value.Value {
	if Ge(n, Int(4)) {
		return Tup()
	}
	return Each(TypeValues("Prio"), func(p *value.Value) *value.Value { return Tup(Add(n, Int(1)), p) })
}

// LoadWithinThree is the invariant load <= 3 of the checks data.
func LoadWithinThree(load *value.Value) bool { return Le(load, Int(3)) }
