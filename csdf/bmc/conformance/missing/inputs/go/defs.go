// Package defs gives the input function of diagram.json, written by hand:
// a map m holding k1 alone, whose entry at the key received is the input
// of Jobs, which m has not at k2.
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
