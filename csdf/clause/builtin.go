package clause

import (
	"fmt"
	"slices"
)

// Op is a builtin of the skeleton, named by its tool word without "@".
type Op string

const (
	// OpEq says Args[0] and Args[1] are equal.
	OpEq Op = "eq"
	// OpNe says Args[0] and Args[1] differ.
	OpNe Op = "ne"
	// OpIn says the key Args[0] is in the domain of the map Args[1].
	OpIn Op = "in"
	// OpNotIn says the key Args[0] is not in the domain of the map Args[1]:
	// the instance it names does not exist.
	OpNotIn Op = "notin"
	// OpEmpty says the map Args[0] has no entries.
	OpEmpty Op = "empty"
	// OpUpdate says the map Args[0] is Args[1] with the key Args[2] mapped
	// to Args[3].
	OpUpdate Op = "update"
	// OpFrame says the map Args[0] agrees with Args[1] everywhere but at the
	// keys Args[2:].
	OpFrame Op = "frame"
	// OpAt says the instance Args[0] is at one of States of its local
	// diagram. A state is a position, not a value, so it is a name and never
	// a term.
	OpAt Op = "at"
	// OpInputs says the fields Args[Inputs:] take one of the valuations the
	// input function Function returns of Args[:Inputs], the state before the
	// step (docs/NEXT_STATE_FUNCTIONS.md, Input functions). Only tools write
	// it, from a CSDF-INPUTS line.
	OpInputs Op = "inputs"
)

// Builtin is a fact a tool states without any clause language
// (docs/CLAUSE_DESIGN.md, P7).
type Builtin struct {
	Op     Op
	Args   []Term
	States []string // OpAt only
	// Function is the input function, and Inputs how many of Args, from the
	// first, are its inputs; the rest are the fields it gives. OpInputs only.
	Function string
	Inputs   int
}

// InputsAndFields are the terms of the @inputs b split at Inputs: the
// inputs its input function is given, and the fields it gives.
func (b Builtin) InputsAndFields() (inputs, fields []Term, err error) {
	if b.Inputs < 0 || b.Inputs > len(b.Args) {
		return nil, nil, fmt.Errorf("@inputs of %s takes %d inputs of %d terms", b.Function, b.Inputs, len(b.Args))
	}
	return b.Args[:b.Inputs], b.Args[b.Inputs:], nil
}

func (Builtin) isFormula() {}

// BuiltinSpec is what is known of a builtin's shape: how many terms it
// takes, whether more may follow, and whether a state name follows them.
type BuiltinSpec struct {
	Terms    int
	Variadic bool
	State    bool
}

var builtins = map[Op]BuiltinSpec{
	OpEq:     {Terms: 2},
	OpNe:     {Terms: 2},
	OpIn:     {Terms: 2},
	OpNotIn:  {Terms: 2},
	OpEmpty:  {Terms: 1},
	OpUpdate: {Terms: 4},
	OpFrame:  {Terms: 2, Variadic: true},
	OpAt:     {Terms: 1, State: true},
	OpInputs: {Terms: 1, Variadic: true},
}

// Spec is the shape of the builtin o; ok is false for a word that names no
// builtin.
func (o Op) Spec() (spec BuiltinSpec, ok bool) {
	spec, ok = builtins[o]
	return spec, ok
}

// CheckStates refuses the states of an @at that are not one or more
// distinct names.
func CheckStates(states []string) error {
	if len(states) == 0 {
		return fmt.Errorf("no state")
	}
	for i, s := range states {
		if slices.Contains(states[:i], s) {
			return fmt.Errorf("the state %s twice", s)
		}
	}
	return nil
}
