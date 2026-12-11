// Package csdfbuiltin is the marker package of the Go glue
// (docs/NO_BUILTIN_SYNTAX.md, Markers): the functions the markers call
// (csdf/glue/golang/markers), so that an atom holding a marker is Go the glue
// compiles. An atom reads this package as csdfbuiltin.
//
// The tools evaluate every lifted construct themselves; these functions
// are what an atom means where the glue evaluates it. A construct the glue
// can evaluate means what the builtin of its name means
// (docs/CLAUSE_DESIGN.md); one only the tools can evaluate, which ranges
// over a type or rewrites a clause, panics with a ValueError.
package csdfbuiltin

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Eq says a and b are equal.
func Eq(a, b *value.Value) bool { return spec.Eq(a, b) }

// Ne says a and b differ.
func Ne(a, b *value.Value) bool { return spec.Ne(a, b) }

// In says key is in of: a key of the map, as spec.In reads it.
func In(key, of *value.Value) bool { return spec.In(key, of) }

// Notin says key is not in of.
func Notin(key, of *value.Value) bool { return !spec.In(key, of) }

// At says the instance r is at one of views of its family.
func At(r *value.Value, views ...string) bool { return spec.At(r, views...) }

// Update says the map after is before with key mapped to v.
func Update(after, before, key, v *value.Value) bool {
	return spec.Eq(after, spec.With(before, key, v))
}

// Frame says the maps after and before agree on every key but keys.
func Frame(after, before *value.Value, keys ...*value.Value) bool {
	outside := func(k *value.Value) bool {
		return !slices.ContainsFunc(keys, func(j *value.Value) bool { return spec.Eq(k, j) })
	}
	return spec.Eq(restricted(after, outside), restricted(before, outside))
}

func restricted(m *value.Value, keep func(*value.Value) bool) *value.Value {
	out := m
	for _, k := range spec.Iter(spec.Keys(m)) {
		if !keep(k) {
			out = spec.Without(out, k)
		}
	}
	return out
}

// Empty says the map m has no entries.
func Empty(m *value.Value) bool { return spec.Len(spec.Keys(m)) == 0 }

// Index is the entry of the map m at key, as spec.Index reads it.
func Index(m, key *value.Value) *value.Value { return spec.Index(m, key) }

// Field is the field name of the record or instance r.
func Field(r *value.Value, name string) *value.Value { return spec.Field(r, name) }

// Int is the integer n, a literal of a marker.
func Int(n int64) *value.Value { return spec.Int(n) }

// Float is the float f, a literal of a marker.
func Float(f float64) *value.Value { return spec.Float(f) }

// Str is the string s, a literal of a marker.
func Str(s string) *value.Value { return spec.Str(s) }

// Bool is the truth value b, a literal of a marker.
func Bool(b bool) *value.Value { return spec.Bool(b) }

// Tup is the tuple of elems, a literal of a marker.
func Tup(elems ...*value.Value) *value.Value { return spec.Tup(elems...) }

// Dict is the map of the keys and values kvs alternates, a literal of a
// marker.
func Dict(kvs ...*value.Value) *value.Value { return spec.Dict(kvs...) }

// NameList is the names a marker of HOLES lists, the arguments of
// csdfbuiltin.Names.
type NameList []*value.Value

// Names is the names of a marker of HOLES.
func Names(names ...*value.Value) NameList { return names }

// PairList is the pairs a marker of PAIRS lists.
type PairList []NameList

// Pairs is the pairs of a marker of PAIRS, each Names of two.
func Pairs(pairs ...NameList) PairList { return pairs }

// byTheTools panics: the construct name is evaluated by the tools, not by
// the glue.
func byTheTools(name string) bool {
	panic(&spec.Error{Kind: spec.ValueError, Msg: "csdfbuiltin." + name + " is evaluated by the tools, not by the glue"})
}

// Exists is evaluated by the tools: it panics.
func Exists(typ string, bound *value.Value, body bool) bool { return byTheTools("Exists") }

// Inputs is evaluated by the tools: it panics.
func Inputs(function string, in, fields NameList) bool { return byTheTools("Inputs") }

// PromoteInputs is evaluated by the tools: it panics.
func PromoteInputs(body bool, m, key *value.Value) bool { return byTheTools("PromoteInputs") }

// Promote is evaluated by the tools: it panics. Its body may be left out,
// the identity on the variables of target.
func Promote(m, key *value.Value, source, target string, body ...bool) bool {
	return byTheTools("Promote")
}

// Create is evaluated by the tools: it panics. Its body may be left out,
// the identity on the variables of target, which then holds none.
func Create(m, key *value.Value, target string, body ...bool) bool { return byTheTools("Create") }

// Remove is evaluated by the tools: it panics.
func Remove(m, key *value.Value, source string) bool { return byTheTools("Remove") }

// Join is evaluated by the tools: it panics.
func Join(a, b bool) bool { return byTheTools("Join") }

// Hide is evaluated by the tools: it panics.
func Hide(body bool, field *value.Value) bool { return byTheTools("Hide") }

// Let is evaluated by the tools: it panics. Its bindings are a hole and a
// term for each.
func Let(body bool, bindings ...*value.Value) bool { return byTheTools("Let") }

// AnyValue is evaluated by the tools: it panics.
func AnyValue(after *value.Value, typ string) bool { return byTheTools("AnyValue") }
