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
	Edge, Conjunct int
	Leaf           string
	Value          bool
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
