package guard

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
)

// Item is an item of the guard criterion (csdf/ircover): of the guard of
// the edge Edge, that the leaf Leaf (guardtree.LeafPaths) of its conjunct
// Conjunct takes Value and determines the guard under masking MC/DC
// (guardtree.Decide).
type Item struct {
	Edge     int    `json:"edge"`
	Conjunct int    `json:"conjunct"`
	Leaf     string `json:"leaf"`
	Value    bool   `json:"value"`
}

// Items are the guard items of edges, the truth structures of their
// guards (model.Edge.Guard), in the order csdfircover names them: by
// edge, then as guardtree.Items orders them.
func Items(edges []model.Edge) []Item {
	var out []Item
	for i, e := range edges {
		for _, g := range guardtree.Items(e.Guard) {
			out = append(out, Item{i, g.Conjunct, g.Leaf, g.Value})
		}
	}
	return out
}

// Determined are the guard items the leaves l of an edge out of a state
// cover, of trees the truth structures of its guard: each leaf that
// determines the guard, with its value (guardtree.Determined); none of an
// edge of no structure.
func Determined(trees []guardtree.Tree, l Leaves) ([]Item, error) {
	if trees == nil {
		return nil, nil
	}
	ds, err := guardtree.Determined(trees, l.Values)
	if err != nil {
		return nil, fmt.Errorf("the leaves of the guard of the edge %d: %w", l.Edge, err)
	}
	out := make([]Item, len(ds))
	for i, d := range ds {
		out[i] = Item{l.Edge, d.Conjunct, d.Leaf, d.Value}
	}
	return out, nil
}

// Judge are the guard items of edges, in the order of Items, that every
// run of runs not going on past the trace's end covers (all), and those
// some run covers but not all of them do (some), a run past the end
// counting toward some alone. A step covers the items its taken edge's
// leaves determine, a leaf true or false, and those a leaf false
// determines of the edges out of its state, taken or not (#552, option
// A).
func Judge(edges []model.Edge, runs []Run) (all, some []Item, err error) {
	ended, covered := 0, map[Item]int{}
	for _, r := range runs {
		items, err := runItems(edges, r)
		if err != nil {
			return nil, nil, fmt.Errorf("guard.Judge: %w", err)
		}
		for g := range items {
			if !r.AfterEnd {
				covered[g]++
			} else if _, ok := covered[g]; !ok {
				covered[g] = 0
			}
		}
		if !r.AfterEnd {
			ended++
		}
	}
	for _, g := range Items(edges) {
		n, ok := covered[g]
		switch {
		case !ok:
		case n == ended:
			all = append(all, g)
		default:
			some = append(some, g)
		}
	}
	return all, some, nil
}

// runItems are the guard items the steps of r cover.
func runItems(edges []model.Edge, r Run) (map[Item]bool, error) {
	out := map[Item]bool{}
	add := func(l Leaves, falseOnly bool) error {
		items, err := Determined(edges[l.Edge].Guard, l)
		for _, g := range items {
			if !falseOnly || !g.Value {
				out[g] = true
			}
		}
		return err
	}
	for _, s := range r.Steps {
		if s.Taken != nil {
			if err := add(*s.Taken, false); err != nil {
				return nil, err
			}
		}
		for _, l := range s.Out {
			if err := add(l, true); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}
