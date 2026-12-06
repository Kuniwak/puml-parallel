package core

import (
	"slices"
	"strings"
)

// AllEvents are the visible events some edge of some diagram in ds is on, an
// event per shape (SameShape), sorted by eventOrder. Each is named by
// EventOfShape of the first diagram in ds with an edge of its shape.
func AllEvents(ds []*Diagram) []Event {
	var events []Event
	for _, d := range ds {
		for _, e := range d.Edges {
			if e.Event.Channel == Tau || slices.ContainsFunc(events, e.Event.SameShape) {
				continue
			}
			events = append(events, d.EventOfShape(e.Event))
		}
	}
	slices.SortFunc(events, eventOrder)
	return append([]Event{}, events...)
}

// Events are the visible events of d, an event per shape, named and sorted
// as AllEvents names and sorts them.
func (d *Diagram) Events() []Event {
	return AllEvents([]*Diagram{d})
}

// CommonEvents are the visible events some edge of every diagram in ds is
// on, named and sorted as AllEvents names and sorts them.
func CommonEvents(ds []*Diagram) []Event {
	var common []Event
	for _, e := range AllEvents(ds) {
		if !slices.ContainsFunc(ds, func(d *Diagram) bool { return !d.hasShape(e) }) {
			common = append(common, e)
		}
	}
	return append([]Event{}, common...)
}

// hasShape says whether d has an edge of the shape of e.
func (d *Diagram) hasShape(e Event) bool {
	return slices.ContainsFunc(d.Edges, func(f Edge) bool { return f.Event.SameShape(e) })
}

// eventOrder orders events by channel, then by the directions of their
// fields in order, "!" before "?" and fewer fields first where one is a
// prefix of the other.
func eventOrder(a, b Event) int {
	if c := strings.Compare(a.Channel, b.Channel); c != 0 {
		return c
	}
	return strings.Compare(directions(a), directions(b))
}

func directions(e Event) string {
	var sb strings.Builder
	for _, f := range e.Fields {
		sb.WriteString(f.Dir())
	}
	return sb.String()
}
