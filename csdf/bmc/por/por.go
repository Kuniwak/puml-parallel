// Package por is the partial-order reduction of a driver's --por: at a
// state, the transitions of one instance of an independent map in place
// of every one, chosen as the walk goes, of the independence the pass
// csdfirpor computes ahead of it (model.Labels.Independent;
// csdfbmc/por.py, csdf/bmc/explore's partialOrder).
package por

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Ample is the reduction by independent, the maps whose instances move
// independently in each control state, each with the edges moving one
// and the received field naming it, of the edges of the model, edges. At
// a state, the transitions of independent maps are grouped by the
// instance they move, in the order first met; of the groups, the smallest
// first, ties in that order, the first neither leading to the state
// itself nor to a state met is taken alone, and every transition when
// none is, or when the group is every transition.
func Ample(independent core.Independence, edges []model.Edge) bfs.Reduce[model.Labelled] {
	return func(s model.State, ts []model.Labelled, met func(model.State) bool) []model.Labelled {
		byMap := independent[s.Control]
		if len(byMap) == 0 {
			return ts
		}
		type group struct {
			m   string
			key *value.Value
			ts  []model.Labelled
		}
		var groups []*group
		for _, t := range ts {
			for _, x := range slices.Sorted(maps.Keys(byMap)) {
				field, ok := byMap[x][t.Edge]
				if !ok {
					continue
				}
				k := t.Values[slices.IndexFunc(edges[t.Edge].Fields, func(f model.Field) bool { return f.Name == field })]
				i := slices.IndexFunc(groups, func(g *group) bool { return g.m == x && value.Equal(g.key, k) })
				if i < 0 {
					groups = append(groups, &group{m: x, key: k})
					i = len(groups) - 1
				}
				groups[i].ts = append(groups[i].ts, t)
			}
		}
		slices.SortStableFunc(groups, func(a, b *group) int { return len(a.ts) - len(b.ts) })
		for _, g := range groups {
			if len(g.ts) == len(ts) {
				break
			}
			if !slices.ContainsFunc(g.ts, func(t model.Labelled) bool { return t.Next.Key().Equal(s.Key()) || met(t.Next) }) {
				return g.ts
			}
		}
		return ts
	}
}
