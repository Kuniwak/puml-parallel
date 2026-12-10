// Package builtins is what the builtins of a clause mean over values
// (docs/CLAUSE_DESIGN.md, P7): the walk of csdf/bmc/explore and a model
// whose transitions are code (csdf/bmc/emitted) decide them alike, here.
package builtins

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// InputsHold says whether fields, the values of the fields an @inputs
// gives, are among valuations, those its input function returns of its
// inputs (docs/NEXT_STATE_FUNCTIONS.md, Input functions).
func InputsHold(valuations [][]*value.Value, fields []*value.Value) bool {
	return slices.ContainsFunc(valuations, func(v []*value.Value) bool { return slices.EqualFunc(v, fields, value.Equal) })
}
