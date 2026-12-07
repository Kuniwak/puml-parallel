package ircover

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
)

// GuardKey is the guard item that the leaf at path of the conjunct-th
// conjunct of the guard of the edge named by edge is v and determines the
// guard: "<edge> / conjunct <i> / <path> : true|false".
func GuardKey(edge cover.Key, conjunct int, path string, v bool) cover.Key {
	return cover.Key{Criterion: CriterionGuard, Item: fmt.Sprintf("%s / conjunct %d / %s : %t", edge.Item, conjunct, path, v)}
}

// guardKeys are the guard items of the edge named by edge, trees the truth
// structures of the conjuncts of its guard: GuardKey true, then false, for
// each leaf of each.
func guardKeys(edge cover.Key, trees []guardtree.Tree) []cover.Key {
	var keys []cover.Key
	for i, t := range trees {
		for _, p := range guardtree.LeafPaths(t) {
			for _, v := range []bool{true, false} {
				keys = append(keys, GuardKey(edge, i, p, v))
			}
		}
	}
	return keys
}
