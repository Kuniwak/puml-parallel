package core

import (
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// EventOfShape is the event standing for the edges of d of the shape of
// shape (SameShape), whatever shape's names: its fields named after those of
// the naming edge (namingEvent), each made fresh against every name renaming
// an edge's field to it could capture - a state variable of d, the name a
// field of another position of an edge of the shape has, and the other
// fields of the event - so that every edge of the shape can be renamed to
// it.
func (d *Diagram) EventOfShape(shape Event) Event {
	vars := map[string]bool{}
	for _, vs := range d.Vars {
		for _, v := range vs {
			vars[v] = true
		}
	}
	ev := Event{Channel: shape.Channel}
	for i, f := range d.namingEvent(shape).Fields {
		taken := maps.Clone(vars)
		for _, e := range d.Edges {
			if !e.Event.SameShape(shape) {
				continue
			}
			for j, g := range e.Event.Fields {
				if j != i {
					taken[g.Name] = true
				}
			}
		}
		for _, g := range ev.Fields {
			taken[g.Name] = true
		}
		ev.Fields = append(ev.Fields, Field{Send: f.Send, Name: clause.Fresh(taken, f.Name)})
	}
	return ev
}

// namingEvent is the event of the naming edge of the shape of shape: the
// first edge of d of the shape, the edges taken in the order of the
// reachable states (ReachableStates), each state's in the order of d.Edges,
// and then the other edges in the order of d.Edges. It is shape itself when
// no edge has the shape.
func (d *Diagram) namingEvent(shape Event) Event {
	reachable := d.ReachableStates()
	var edges []Edge
	for _, s := range reachable {
		for _, e := range d.Edges {
			if e.Src == s {
				edges = append(edges, e)
			}
		}
	}
	for _, e := range d.Edges {
		if !slices.Contains(reachable, e.Src) {
			edges = append(edges, e)
		}
	}
	for _, e := range edges {
		if e.Event.SameShape(shape) {
			return e.Event
		}
	}
	return shape
}
