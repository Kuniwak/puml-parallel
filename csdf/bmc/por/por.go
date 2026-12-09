// Package por is the partial-order reduction of a driver's --por: at a
// state, the transitions of one instance of an independent map in place
// of every one, chosen as the walk goes, of the independence the pass
// csdfirpor computes ahead of it (model.Labels.Independent;
// csdfbmc/por.py, csdf/bmc/explore's partialOrder).
package por

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Group is the transitions out of a state that move one instance: that
// at Key of the map Map.
type Group struct {
	Map         string
	Key         *value.Value
	Transitions []model.Labelled
}

// Groups are the transitions of ts moving an instance of a map of byMap,
// the maps independent at their state, each with the edges moving one and
// the received field naming it, grouped by the instance they move, in the
// order first met; edges are the model's. A field of byMap not of its
// edge panics: Ample, the reduction a driver takes, refuses such an
// independence before any state.
func Groups(byMap map[string]map[int]string, edges []model.Edge, ts []model.Labelled) []Group {
	var groups []Group
	for _, t := range ts {
		for _, x := range slices.Sorted(maps.Keys(byMap)) {
			field, ok := byMap[x][t.Edge]
			if !ok {
				continue
			}
			at, _ := edges[t.Edge].FieldIndex(field)
			k := t.Values[at]
			i := slices.IndexFunc(groups, func(g Group) bool { return g.Map == x && value.Equal(g.Key, k) })
			if i < 0 {
				groups = append(groups, Group{Map: x, Key: k})
				i = len(groups) - 1
			}
			groups[i].Transitions = append(groups[i].Transitions, t)
		}
	}
	return groups
}

// Ample is the reduction by independent, the maps whose instances move
// independently in each control state, of the edges of the model, edges.
// At a state, of its Groups, the smallest first, ties in the order met,
// the first neither leading to the state itself nor to a state met is
// taken alone, and every transition when none is, or when the group is
// every transition. An independence naming an edge not among edges, or a
// field not of its edge, is refused.
func Ample(independent core.Independence, edges []model.Edge) (bfs.Reduce[model.Labelled], error) {
	for _, g := range slices.Sorted(maps.Keys(independent)) {
		for _, x := range slices.Sorted(maps.Keys(independent[g])) {
			for _, i := range slices.Sorted(maps.Keys(independent[g][x])) {
				if i < 0 || i >= len(edges) {
					return nil, fmt.Errorf("por.Ample: the edge %d of %s at %s is not among the %d edges", i, x, g, len(edges))
				}
				if _, ok := edges[i].FieldIndex(independent[g][x][i]); !ok {
					return nil, fmt.Errorf("por.Ample: the edge %d (%s) of %s at %s has no field %s", i, edges[i].Channel, x, g, independent[g][x][i])
				}
			}
		}
	}
	return func(s model.State, ts []model.Labelled, met func(model.State) (bool, error)) ([]model.Labelled, error) {
		groups := Groups(independent[s.Control], edges, ts)
		slices.SortStableFunc(groups, func(a, b Group) int { return len(a.Transitions) - len(b.Transitions) })
		for _, g := range groups {
			if len(g.Transitions) == len(ts) {
				break
			}
			closes, err := closesACycle(s, g.Transitions, met)
			if err != nil {
				return nil, err
			}
			if !closes {
				return g.Transitions, nil
			}
		}
		return ts, nil
	}, nil
}

// closesACycle says whether one of ts leads back to s or to a state met
// so far, which the cycle proviso does not take a group of.
func closesACycle(s model.State, ts []model.Labelled, met func(model.State) (bool, error)) (bool, error) {
	for _, t := range ts {
		if t.Next.Key().Equal(s.Key()) {
			return true, nil
		}
		if ok, err := met(t.Next); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}
