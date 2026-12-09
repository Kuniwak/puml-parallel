// Package defs names the atoms of the diagram of the case: each reads the
// names of its parameters.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Pairs are the pairs of n and k after an inc of n: n+1 with ten times
// it, and n+5 with 0, which no inc gives.
func Pairs(n *value.Value) *value.Value {
	return SetOf(Tup(Add(n, Int(1)), Mul(Add(n, Int(1)), Int(10))), Tup(Add(n, Int(5)), Int(0)))
}

// Tenfold is that k is ten times n, as each inc gives it.
func Tenfold(n, k *value.Value) bool { return Eq(k, Mul(n, Int(10))) }
