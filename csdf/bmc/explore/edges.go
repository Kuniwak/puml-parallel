package explore

import (
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Edges are the edges of m as a driver reads them (model.Labels), checks
// giving the ghosts each event updates.
func Edges(m *Model, checks protocol.Checks) []model.Edge {
	out := make([]model.Edge, len(m.edges))
	for i := range m.edges {
		e := &m.edges[i]
		var ghosts []string
		for _, g := range checks.Ghosts {
			if _, ok := g.Updates[e.channel]; ok {
				ghosts = append(ghosts, g.Name)
			}
		}
		slices.Sort(ghosts)
		fields := make([]model.Field, len(e.fields))
		for j, f := range e.fields {
			fields[j] = model.Field{Name: f.Name, Send: f.Send}
		}
		out[i] = model.Edge{Src: e.src, Channel: e.channel, Fields: fields, SelfLoop: e.src == e.dst, ReadOrWritten: slices.Sorted(maps.Keys(readOrWritten(e))),
			Written: slices.Sorted(maps.Keys(written(e, m.vars[e.dst]))), Ghosts: ghosts}
	}
	return out
}
