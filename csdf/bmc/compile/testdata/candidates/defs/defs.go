// Package defs gives the input function of CANDIDATES.puml.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v11/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// Pairs gives one candidate per empty box and item made.
func Pairs(boxes, items *value.Value) *value.Value {
	var out []*value.Value
	for _, b := range Iter(boxes) {
		if !At(Index(boxes, b), "empty") {
			continue
		}
		for _, i := range Iter(items) {
			out = append(out, Tup(b, i))
		}
	}
	return Tup(out...)
}
