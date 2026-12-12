package ircover

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
)

// GuardKey is the guard item that the leaf at path of the conjunct-th
// conjunct of the guard of the edge named by edge is v and determines the
// guard: "<edge> / conjunct <i> / <path> : true|false".
func GuardKey(edge cover.Key, conjunct int, path string, v bool) cover.Key {
	return cover.Key{Criterion: CriterionGuard, Item: fmt.Sprintf("%s / conjunct %d / %s : %t", edge.Item, conjunct, path, v)}
}

// guardKeys are the guard items of the edge named by edge, trees the truth
// structures of the conjuncts of its guard, in the order of
// guardtree.Items.
func guardKeys(edge cover.Key, trees []guardtree.Tree) []cover.Key {
	var keys []cover.Key
	for _, g := range guardtree.Items(trees) {
		keys = append(keys, GuardKey(edge, g.Conjunct, g.Leaf, g.Value))
	}
	return keys
}

// GuardRows are the rows of the guard items all, every run of the trace
// named name covers, and the keys of some, only some runs cover
// (guard.Judge), each named by its edge as the edge criterion names it.
func (it *Items) GuardRows(name string, all, some []guard.Item) (rows []cover.Row, partial []cover.Key) {
	for _, g := range all {
		k := it.guardKey(g)
		rows = append(rows, cover.Row{Candidate: name, Criterion: k.Criterion, Item: k.Item})
	}
	for _, g := range some {
		partial = append(partial, it.guardKey(g))
	}
	return rows, partial
}

// guardKey is the key of the guard item g.
func (it *Items) guardKey(g guard.Item) cover.Key {
	return GuardKey(it.EdgeKey(g.Edge), g.Conjunct, g.Leaf, g.Value)
}
