package witness

import (
	"context"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
)

// GuardItem is an item of the guard criterion (guard.Item).
type GuardItem = guard.Item

// fileOf is the name of the witness of g: guard-E-C-P-V.json, P the path
// of the leaf, its steps joined by "-".
func fileOf(g GuardItem) string {
	return fmt.Sprintf("guard-%d-%d-%s-%t.json", g.Edge, g.Conjunct, strings.ReplaceAll(g.Leaf, "/", "-"), g.Value)
}

// takenItems are the guard items the pair t covers, taken out of s: those
// its leaves determine (guard.Taken), a leaf true among them, as only a
// step taking an edge covers one (#552, option A).
func (x *search) takenItems(ctx context.Context, s model.State, t take) ([]GuardItem, error) {
	l, ok, err := guard.Taken(ctx, x.m, s, t.Labelled)
	if err != nil || !ok {
		return nil, err
	}
	return guard.Determined(x.edges[l.Edge].Guard, l)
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
		items, err := guard.Determined(x.edges[l.Edge].Guard, l)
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
