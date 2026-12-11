// Package defs gives the types and the input function of HIDDEN.json here, that of
// csdf/bmc/explore/testdata in the Go glue: start?job hidden, job bound by ∃.
package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Jobs is the job after n, none after 3.
func Jobs(n *value.Value) *value.Value {
	if Ge(n, Int(3)) {
		return Tup()
	}
	return Tup(Tup(Add(n, Int(1))))
}

// N is the values of the type N.
func N() checks.Domain { return checks.Listed(Int(0), Int(1), Int(2), Int(3)) }

// Job is the values of the type Job.
func Job() checks.Domain { return checks.Listed(Int(0), Int(1), Int(2), Int(3), Int(4)) }
