package ircover

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// LeafPaths names each leaf of t, in order, by its path from the root: the
// steps "or.<i>", "and.<i>" and "not" joined by "/", a leaf at the root
// being "leaf".
func LeafPaths(t glue.Tree) []string {
	if t.Leaf != nil {
		return []string{"leaf"}
	}
	var paths []string
	step := func(name string, sub glue.Tree) {
		for _, p := range LeafPaths(sub) {
			if p == "leaf" {
				paths = append(paths, name)
			} else {
				paths = append(paths, name+"/"+p)
			}
		}
	}
	for i, sub := range t.Or {
		step(fmt.Sprintf("or.%d", i), sub)
	}
	for i, sub := range t.And {
		step(fmt.Sprintf("and.%d", i), sub)
	}
	if t.Not != nil {
		step("not", *t.Not)
	}
	return paths
}
