package core

import (
	"maps"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// EventOfShape is the event standing for the edges of d of the shape of
// shape (SameShape): its fields named after shape's, each made fresh against
// every name renaming an edge's field to it could capture - a state variable
// of d, the name a field of another position of an edge of the shape has,
// and the other fields of the event - so that every edge of the shape can be
// renamed to it.
func (d *Diagram) EventOfShape(shape Event) Event {
	vars := map[string]bool{}
	for _, vs := range d.Vars {
		for _, v := range vs {
			vars[v] = true
		}
	}
	ev := Event{Channel: shape.Channel}
	for i, f := range shape.Fields {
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
