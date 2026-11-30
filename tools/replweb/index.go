package replweb

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
)

// Index is what the page reads of a diagram to find an edge by what it
// is, its ends and its event, rather than by where it is drawn: Edges, the
// edges the diagram's own source writes, and Local, for a promoted diagram,
// the local edges of each family by its map.
type Index struct {
	Edges []IndexedEdge                 `json:"edges"`
	Local map[string][]IndexedLocalEdge `json:"local,omitempty"`
}

// IndexedEdge is an edge the diagram's source writes on Line: its ends,
// its event as written (Event.Label) and its channel.
type IndexedEdge struct {
	Src     string `json:"src"`
	Dst     string `json:"dst"`
	Event   string `json:"event"`
	Channel string `json:"channel"`
	Line    int    `json:"line"`
}

// IndexedLocalEdge is the local edge Edge of a family (core.Move.Edge):
// its ends, its channel, and its order among its parallels.
type IndexedLocalEdge struct {
	Edge     int    `json:"edge"`
	Src      string `json:"src"`
	Dst      string `json:"dst"`
	Channel  string `json:"channel"`
	Parallel int    `json:"parallel,omitempty"`
}

// IndexOf is the index of d: its edges read from a line, in order, and
// each local edge an edge of d moves, once, in the order d first moves it.
func IndexOf(d *core.Diagram) Index {
	idx := Index{Edges: []IndexedEdge{}}
	for _, e := range d.Edges {
		if e.Line > 0 {
			idx.Edges = append(idx.Edges, IndexedEdge{Src: e.Src, Dst: e.Dst, Event: e.Event.Label(), Channel: e.Event.Channel, Line: e.Line})
		}
		for _, m := range e.Moves {
			if idx.Local == nil {
				idx.Local = map[string][]IndexedLocalEdge{}
			}
			if slices.ContainsFunc(idx.Local[m.Map], func(l IndexedLocalEdge) bool { return l.Edge == m.Edge }) {
				continue
			}
			idx.Local[m.Map] = append(idx.Local[m.Map], IndexedLocalEdge{Edge: m.Edge, Src: m.Src, Dst: m.Dst, Channel: e.Event.Channel, Parallel: m.Parallel})
		}
	}
	return idx
}
