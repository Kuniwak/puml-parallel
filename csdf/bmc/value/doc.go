// Package value holds the values of the bounded model checker: null, truth
// values, integers of any size, floats, strings, tuples, sets, maps, recs
// (instances of a family: a state and a map of fields) and the value left
// out by the cone of influence.
//
// Values are immutable and compared by kind as well as by content
// (docs/CLAUSE_DESIGN.md, Literals): 1, true and 1.0 are three values,
// negative zero is zero, and sets and maps are equal whatever the order
// they were built in. Each value is hashed once, when it is made, and its
// elements and entries are kept in one order, the same in every run
// (Compare).
//
// An Interner keeps each value once, all the way down, and a Visited keeps
// the states a walk has seen. FromWire and ToWire read and write values in
// the evaluator protocol's tagged JSON encoding (csdfbmc/protocol.py).
//
// This is the checker's value model. The model of csdf/core (core.Value,
// values as encoding/json decodes them, keyed by core.Key) is separate.
package value
