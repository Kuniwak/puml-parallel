// Package defs names the atoms of the diagram of the case and the function
// its checks data (checks.json) names: each reads the names of its
// parameters.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Below is that n is below 2, where the counter stops counting.
func Below(n *value.Value) bool { return Lt(n, Int(2)) }

// Next is the record of n + 1, keyed n below 1 and m from 1 on, which
// breaks the precondition that its keys are the out keys.
func Next(n *value.Value) *value.Value {
	if Lt(n, Int(1)) {
		return Tup(Dict(Str("n"), Add(n, Int(1))))
	}
	return Tup(Dict(Str("m"), Add(n, Int(1))))
}

// AddStep is steps after one more inc.
func AddStep(steps *value.Value) *value.Value { return Add(steps, Int(1)) }

// StepsCounted is that the ghost steps counts the incs of n.
func StepsCounted(n, steps *value.Value) bool { return Eq(n, steps) }

// FewSteps is that fewer than two incs were made.
func FewSteps(steps *value.Value) bool { return Lt(steps, Int(2)) }
