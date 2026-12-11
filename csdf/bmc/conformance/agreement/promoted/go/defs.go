// Package defs gives the input function of INPUTS.puml.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Jobs is the job after the count n, none from 3 on.
func Jobs(n *value.Value) *value.Value {
	if Lt(n, Int(3)) {
		return Tup(Tup(Add(n, Int(1))))
	}
	return Tup()
}
