package core

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Alike says whether e and o are one edge written twice: their sources,
// targets, events, guards and posts equal as data, as written, hints
// included; where each was drawn and what moves it are no part of it. Two
// clauses equal in meaning but written apart, even alpha-equal, are not
// alike.
func (e Edge) Alike(o Edge) bool {
	return e.Src == o.Src && e.Dst == o.Dst &&
		e.Event.Channel == o.Event.Channel && slices.Equal(e.Event.Fields, o.Event.Fields) &&
		clause.EqualAsWritten(e.Guard, o.Guard) && clause.EqualAsWritten(e.Post, o.Post)
}

// EdgesDistinct reports, as an error naming both where they were drawn, two
// edges of d alike (Edge.Alike), or two end edges from one state, which
// are alike as an end edge is its source alone: an edge written twice
// means what it does once (P □ P = P).
func (d *Diagram) EdgesDistinct() error {
	for i, e := range d.Edges {
		if j := slices.IndexFunc(d.Edges[i+1:], e.Alike); j >= 0 {
			o := d.Edges[i+1+j]
			return twiceError(e.Name()+DrawnNote(e.Drawn), o.Name()+DrawnNote(o.Drawn))
		}
	}
	for i, e := range d.Ends {
		if j := slices.IndexFunc(d.Ends[i+1:], func(o End) bool { return o.Src == e.Src }); j >= 0 {
			o := d.Ends[i+1+j]
			return twiceError(e.Name()+DrawnNote(e.Drawn), o.Name()+DrawnNote(o.Drawn))
		}
	}
	return nil
}

// twiceError is the refusal of two edges alike, each named as given.
func twiceError(e, o string) error {
	return fmt.Errorf("%s and %s are two edges alike, of one source, target, event, guard and post as written; write it once, as an edge twice means what it does once", e, o)
}

// Dedup are edges with each edge alike an earlier one (Edge.Alike) and of
// the same moves merged into that earlier one, which keeps the positions
// of both (Merged): what a builder makes of two edges that come out alike.
// Edges alike but of other moves stay apart.
func Dedup(edges []Edge) []Edge {
	var out []Edge
	for _, e := range edges {
		i := slices.IndexFunc(out, func(o Edge) bool { return o.Alike(e) && slices.Equal(o.Moves, e.Moves) })
		if i < 0 {
			out = append(out, e)
			continue
		}
		out[i].Drawn = Merged(out[i].Drawn, e.Drawn)
	}
	return out
}
