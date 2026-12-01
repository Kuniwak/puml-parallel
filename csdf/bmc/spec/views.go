package spec

import (
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
)

// At is at(r, VIEW, ...): whether the instance r is at one of views, each
// a view of its family (docs/PROMOTION.md, Observations), as
// csdfbmc.values.at says. r that is no instance, or a view that is not of
// its family, is a ValueError.
func At(r *value.Value, views ...string) bool {
	if r.Kind() != value.KindInstance {
		throw(ValueError, "at reads an instance of a family, not the %v %v", r.Kind(), r)
	}
	at, of := r.Views()
	for _, v := range views {
		if !slices.Contains(of, v) {
			throw(ValueError, "at: %s is no view of the instance; its views are %s", v, strings.Join(of, ", "))
		}
	}
	return slices.ContainsFunc(views, func(v string) bool { return slices.Contains(at, v) })
}
