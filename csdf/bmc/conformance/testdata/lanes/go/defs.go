// Package defs gives the input function of LANES.puml.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Jobs are the jobs a start may take after n, each with its lane: none
// after 4.
func Jobs(n, load *value.Value) *value.Value {
	if Ge(n, Int(4)) {
		return Tup()
	}
	return Tup(
		Tup(Add(n, Int(1)), Str("a")),
		Tup(Add(n, Int(2)), Str("c")),
		Tup(Add(n, Int(2)), Str("b")),
		Tup(n, Str("a")),
	)
}

// LoadWithinThree is the invariant load <= 3 of the checks data.
func LoadWithinThree(load *value.Value) bool { return Le(load, Int(3)) }
