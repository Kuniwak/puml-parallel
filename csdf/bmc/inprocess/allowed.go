package inprocess

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
)

// Allowed are the lists of values after the step a post atom allows, of
// its primed arguments in order, from v, the value of its right side: v
// itself (Eq), or each element of the collection v (In), as
// csdfbmc.python_glue's atom_post gives them. places is nil when the left
// names one value; else the j-th primed argument is the element places[j]
// of each tuple. A tuple of another length panics with a spec.ValueError.
func Allowed(v *value.Value, in bool, places []int) [][]*value.Value {
	options := []*value.Value{v}
	if in {
		options = spec.Iter(v)
	}
	out := make([][]*value.Value, len(options))
	for i, o := range options {
		if places == nil {
			out[i] = []*value.Value{o}
			continue
		}
		elems := spec.Iter(o)
		if len(elems) != len(places) {
			panic(&spec.Error{Kind: spec.ValueError, Msg: fmt.Sprintf("a post atom gives %d values after the step, but %v has %d", len(places), o, len(elems))})
		}
		vs := make([]*value.Value, len(places))
		for j, p := range places {
			vs[j] = elems[p]
		}
		out[i] = vs
	}
	return out
}
