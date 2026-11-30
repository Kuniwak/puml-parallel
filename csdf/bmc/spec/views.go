package spec

import (
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// Place is what a local state of a family says of an instance there: the
// views it is at, At, among the views of its family, Of
// (docs/PROMOTION.md, Observations).
type Place struct {
	At, Of []string
}

// Views are the places of the local states of the families of a diagram,
// by state, which At reads.
type Views struct {
	places map[string]Place
}

// NewViews are the Views of places, a local state -> its place.
func NewViews(places map[string]Place) *Views {
	return &Views{places: places}
}

// At is at(r, VIEW, ...): whether the instance r is at one of views. r
// that is no instance is a TypeError; r at a state of no place, or a view
// that is not of its family, a ValueError.
func (vs *Views) At(r *value.Value, views ...string) bool {
	if r.Kind() != value.KindRec {
		throw(TypeError, "at reads an instance of a family, not the %v %v", r.Kind(), r)
	}
	p, ok := vs.places[r.State()]
	if !ok {
		throw(ValueError, "at: the instance %v is at %s, which has no views", r, r.State())
	}
	for _, v := range views {
		if !slices.Contains(p.Of, v) {
			throw(ValueError, "at: %s is no view of the instance; its views are %s", v, strings.Join(p.Of, ", "))
		}
	}
	return slices.ContainsFunc(views, func(v string) bool { return slices.Contains(p.At, v) })
}
