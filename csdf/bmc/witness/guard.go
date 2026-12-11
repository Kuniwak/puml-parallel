package witness

import (
	"context"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
)

// GuardItem is an item of the guard criterion (csdf/ircover): of the
// guard of the edge Edge, that the leaf Leaf (guardtree.LeafPaths) of its
// conjunct Conjunct takes Value and determines the guard under masking
// MC/DC (guardtree.Decide).
type GuardItem struct {
	Edge, Conjunct int
	Leaf           string
	Value          bool
}

// file is the name of the witness of g: guard-E-C-P-V.json, P the path
// of the leaf, its steps joined by "-".
func (g GuardItem) file() string {
	return fmt.Sprintf("guard-%d-%d-%s-%t.json", g.Edge, g.Conjunct, strings.ReplaceAll(g.Leaf, "/", "-"), g.Value)
}

// guardItems are the guard items of edges, the truth structures of their
// guards (model.Edge.Guard), in the order csdfircover names them: by
// edge, conjunct and leaf, true before false.
func guardItems(edges []model.Edge) []GuardItem {
	var out []GuardItem
	for i, e := range edges {
		for c, t := range e.Guard {
			for _, p := range guardtree.LeafPaths(t) {
				out = append(out, GuardItem{i, c, p, true}, GuardItem{i, c, p, false})
			}
		}
	}
	return out
}

// determined are the guard items the leaves l of an edge out of a state
// cover, of trees the truth structures of its guard: each leaf that
// determines the guard, with its value (guardtree.Determined); none of an
// edge of no structure.
func determined(trees []guardtree.Tree, l guard.Leaves) ([]GuardItem, error) {
	if trees == nil {
		return nil, nil
	}
	ds, err := guardtree.Determined(trees, l.Values)
	if err != nil {
		return nil, fmt.Errorf("the leaves of the guard of the edge %d: %w", l.Edge, err)
	}
	out := make([]GuardItem, len(ds))
	for i, d := range ds {
		out[i] = GuardItem{l.Edge, d.Conjunct, d.Leaf, d.Value}
	}
	return out, nil
}

// takenItems are the guard items the pair t covers, taken out of s: those
// its leaves determine (guard.Taken), a leaf true among them, as only a
// step taking an edge covers one (#552, option A).
func (x *search) takenItems(ctx context.Context, s model.State, t take) ([]GuardItem, error) {
	l, ok, err := guard.Taken(ctx, x.m, s, t.Labelled)
	if err != nil || !ok {
		return nil, err
	}
	return determined(x.edges[l.Edge].Guard, l)
}

// falseItems are the guard items of a leaf false that the edges out of s
// cover, taken or not, per tuple of their inputs (guard.Out).
func (x *search) falseItems(ctx context.Context, s model.State) ([]GuardItem, error) {
	ls, err := guard.Out(ctx, x.m, s)
	if err != nil {
		return nil, err
	}
	var out []GuardItem
	for _, l := range ls {
		items, err := determined(x.edges[l.Edge].Guard, l)
		if err != nil {
			return nil, err
		}
		for _, g := range items {
			if !g.Value {
				out = append(out, g)
			}
		}
	}
	return out, nil
}
