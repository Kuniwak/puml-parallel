// Package builtins is what the builtins of a clause mean over values
// (docs/CLAUSE_DESIGN.md, P7): the walk of csdf/bmc/explore and a model
// whose transitions are code (csdf/bmc/emitted) decide them alike, here.
package builtins

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Function is a builtin decided over values: Name, its function here,
// which code written of a clause calls with the values of its terms and,
// for @at, its states; and Holds, the same of the values of its terms,
// args, in order, and of states.
type Function struct {
	Name  string
	Holds func(states []string, args []*value.Value) (bool, error)
}

// Functions are the builtins decided over values, by their op; @inputs,
// which asks an input function (InputsHold), is none of them.
var Functions = map[clause.Op]Function{
	clause.OpEq:     {"Eq", func(_ []string, a []*value.Value) (bool, error) { return Eq(a[0], a[1]), nil }},
	clause.OpNe:     {"Ne", func(_ []string, a []*value.Value) (bool, error) { return Ne(a[0], a[1]), nil }},
	clause.OpIn:     {"In", func(_ []string, a []*value.Value) (bool, error) { return In(a[0], a[1]) }},
	clause.OpNotIn:  {"NotIn", func(_ []string, a []*value.Value) (bool, error) { return NotIn(a[0], a[1]) }},
	clause.OpEmpty:  {"Empty", func(_ []string, a []*value.Value) (bool, error) { return Empty(a[0]) }},
	clause.OpUpdate: {"Updated", func(_ []string, a []*value.Value) (bool, error) { return Updated(a[0], a[1], a[2], a[3]) }},
	clause.OpFrame:  {"Framed", func(_ []string, a []*value.Value) (bool, error) { return Framed(a[0], a[1], a[2:]...) }},
	clause.OpAt:     {"At", func(s []string, a []*value.Value) (bool, error) { return At(a[0], s...) }},
}

// Holds says whether the builtin op, of the states states for @at, holds
// of args, the values of its terms in order (Functions).
func Holds(op clause.Op, states []string, args []*value.Value) (bool, error) {
	f, ok := Functions[op]
	if !ok {
		return false, fmt.Errorf("unknown builtin @%s", op)
	}
	return f.Holds(states, args)
}

// Eq says whether a and b are equal: @eq(a, b).
func Eq(a, b *value.Value) bool { return value.Equal(a, b) }

// Ne says whether a and b differ: @ne(a, b).
func Ne(a, b *value.Value) bool { return !value.Equal(a, b) }

// In says whether the map m has an entry at k: @in(k, m).
func In(k, m *value.Value) (bool, error) {
	if err := isMap(clause.OpIn, m); err != nil {
		return false, err
	}
	_, ok := m.Get(k)
	return ok, nil
}

// NotIn says whether the map m has no entry at k: @notin(k, m).
func NotIn(k, m *value.Value) (bool, error) {
	if err := isMap(clause.OpNotIn, m); err != nil {
		return false, err
	}
	_, ok := m.Get(k)
	return !ok, nil
}

// Empty says whether the map m has no entry: @empty(m).
func Empty(m *value.Value) (bool, error) {
	if err := isMap(clause.OpEmpty, m); err != nil {
		return false, err
	}
	return m.Len() == 0, nil
}

// Updated says whether the map m1 is m0 with the entry at k v:
// @update(m1, m0, k, v).
func Updated(m1, m0, k, v *value.Value) (bool, error) {
	if err := isMap(clause.OpUpdate, m1, m0); err != nil {
		return false, err
	}
	return value.Equal(m1, m0.Set(k, v)), nil
}

// Framed says whether the maps m1 and m0 agree on every key but keys:
// @frame(m1, m0, keys...).
func Framed(m1, m0 *value.Value, keys ...*value.Value) (bool, error) {
	if err := isMap(clause.OpFrame, m1, m0); err != nil {
		return false, err
	}
	for _, pair := range [][2]*value.Value{{m0, m1}, {m1, m0}} {
		for k, v := range pair[0].Entries() {
			if Among(k, keys) {
				continue
			}
			w, ok := pair[1].Get(k)
			if !ok || !value.Equal(v, w) {
				return false, nil
			}
		}
	}
	return true, nil
}

// Frame is the map after a step a post gives by @frame(m', base, keys...)
// and, per key, @at(m'[key], s) of a state s holding no variable or
// @notin(key, m'): base with the entry of each key the instance at the
// state of entries, in order, or none of a nil one. The walk makes it
// too, of any number of frames (explore's framedChoices), a transitional
// duplicate until step 1.6 of #515 removes the walk.
func Frame(base *value.Value, keys, entries []*value.Value) (*value.Value, error) {
	if err := isMap(clause.OpFrame, base); err != nil {
		return nil, err
	}
	out := base
	for i, k := range keys {
		if entries[i] == nil {
			out = out.Without(k)
			continue
		}
		out = out.Set(k, entries[i])
	}
	return out, nil
}

// At says whether the instance r is at one of states: @at(r, states...).
func At(r *value.Value, states ...string) (bool, error) {
	if r.Kind() != value.KindRec {
		return false, fmt.Errorf("@at of %v, which is not an instance", r)
	}
	return slices.Contains(states, r.State()), nil
}

// Lookup is the entry of the map m at k, the term m[k], and whether m
// has one; a formula reading an entry m has not does not hold.
func Lookup(m, k *value.Value) (*value.Value, bool, error) {
	if m.Kind() != value.KindMap {
		return nil, false, fmt.Errorf("%v is not a map, which an entry is read of", m)
	}
	v, ok := m.Get(k)
	return v, ok, nil
}

// Among says whether k is one of keys.
func Among(k *value.Value, keys []*value.Value) bool {
	return slices.ContainsFunc(keys, func(j *value.Value) bool { return value.Equal(k, j) })
}

func isMap(op clause.Op, vs ...*value.Value) error {
	for _, v := range vs {
		if v.Kind() != value.KindMap {
			return fmt.Errorf("@%s of %v, which is not a map", op, v)
		}
	}
	return nil
}

// InputsHold says whether fields, the values of the fields an @inputs
// gives, are among valuations, those its input function returns of its
// inputs (docs/NEXT_STATE_FUNCTIONS.md, Input functions).
func InputsHold(valuations [][]*value.Value, fields []*value.Value) bool {
	return slices.ContainsFunc(valuations, func(v []*value.Value) bool { return slices.EqualFunc(v, fields, value.Equal) })
}
