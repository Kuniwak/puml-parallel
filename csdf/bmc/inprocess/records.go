package inprocess

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Records are the records v, what a next-state function of the Go glue
// returns, gives: each element of the collection v, a map from the names
// of the diagram, each a string, to their values after the step
// (docs/NEXT_STATE_FUNCTIONS.md, Next-state functions), as the dicts a
// next-state function of csdfbmc.python_glue returns. An element that is
// no map, or a key that is no string, panics with a spec.TypeError.
func Records(v *value.Value) []map[string]*value.Value {
	elems := spec.Iter(v)
	out := make([]map[string]*value.Value, len(elems))
	for i, e := range elems {
		if e.Kind() != value.KindMap {
			panic(&spec.Error{Kind: spec.TypeError, Msg: "a next-state function returns records, maps from names to values, not the " + e.Kind().String() + " " + e.String()})
		}
		r := make(map[string]*value.Value, e.Len())
		for k, x := range e.InOrder() {
			if k.Kind() != value.KindString {
				panic(&spec.Error{Kind: spec.TypeError, Msg: "a record a next-state function returns is keyed by names, strings, not the " + k.Kind().String() + " " + k.String()})
			}
			r[k.Str()] = x
		}
		out[i] = r
	}
	return out
}
