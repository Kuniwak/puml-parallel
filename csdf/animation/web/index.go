package web

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Index is what the page reads of a diagram to find a state or an edge by
// what it is, an edge by its ends and its event, rather than by where it
// is drawn: States, the states of the diagram; Edges, the edges its own
// source writes; and, for a promoted diagram, LocalStates and Local, the
// local states and edges of each family by its map.
type Index struct {
	States      []string                      `json:"states"`
	Edges       []IndexedEdge                 `json:"edges"`
	LocalStates map[string][]string           `json:"local_states,omitempty"`
	Local       map[string][]IndexedLocalEdge `json:"local,omitempty"`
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

// IndexOf is the index of d, read from file: its states, its edges drawn
// in file, each at its line there (core.LineIn), in order, the local states of its families, and each local edge an edge of
// d moves, once, in the order d first moves it.
func IndexOf(file string, d *core.Diagram) Index {
	idx := Index{States: d.States, Edges: []IndexedEdge{}}
	for _, f := range d.Families {
		if idx.LocalStates == nil {
			idx.LocalStates = map[string][]string{}
		}
		idx.LocalStates[f.Map] = f.States
	}
	for _, e := range d.Edges {
		if line := core.LineIn(e.Drawn, file); line > 0 {
			idx.Edges = append(idx.Edges, IndexedEdge{Src: e.Src, Dst: e.Dst, Event: e.Event.Label(), Channel: e.Event.Channel, Line: line})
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
