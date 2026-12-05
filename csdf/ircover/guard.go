package ircover

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/cover"
)

// Tree is the truth structure of a guard conjunct: exactly one of Or, And,
// Not and Leaf is set, a Leaf being one of its conditions.
type Tree struct {
	Or, And []Tree
	Not     *Tree
	Leaf    bool
}

// LeafPaths names each leaf of t, in order, by its path from the root: the
// steps "or.<i>", "and.<i>" and "not" joined by "/", a leaf at the root
// being "leaf".
func LeafPaths(t Tree) []string {
	if t.Leaf {
		return []string{"leaf"}
	}
	var paths []string
	step := func(name string, sub Tree) {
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

// Decide is the value of a guard, the conjunction of trees, its leaves
// valued by values (values[i] those of trees[i] in the order of LeafPaths),
// and per leaf whether it determines the value under masking MC/DC: every
// and above it has its other operands true, and every or above it false.
func Decide(trees []Tree, values [][]bool) (bool, [][]bool) {
	top := Tree{And: trees}
	var flat []bool
	for _, vs := range values {
		flat = append(flat, vs...)
	}
	n, _ := evaluate(top, flat)
	deter := make([]bool, 0, len(flat))
	n.mark(true, &deter)
	out := make([][]bool, len(values))
	for i, vs := range values {
		out[i], deter = deter[:len(vs)], deter[len(vs):]
	}
	return n.value, out
}

// node is a tree evaluated: its value and its operands evaluated.
type node struct {
	value bool
	leaf  bool
	op    string // "or", "and" or "not"
	subs  []node
}

// evaluate is t evaluated, its leaves taking the first values of flat in
// order, and the values of flat its leaves leave.
func evaluate(t Tree, flat []bool) (node, []bool) {
	if t.Leaf {
		return node{value: flat[0], leaf: true}, flat[1:]
	}
	if t.Not != nil {
		sub, rest := evaluate(*t.Not, flat)
		return node{value: !sub.value, op: "not", subs: []node{sub}}, rest
	}
	// An operand of value absorbing decides and or or alone.
	op, operands, absorbing := "and", t.And, false
	if t.Or != nil {
		op, operands, absorbing = "or", t.Or, true
	}
	n := node{op: op, value: !absorbing}
	for _, o := range operands {
		var sub node
		sub, flat = evaluate(o, flat)
		n.subs = append(n.subs, sub)
		if sub.value == absorbing {
			n.value = absorbing
		}
	}
	return n, flat
}

// mark appends to deter, per leaf of n in order, whether it determines the
// guard, unmasked saying whether n does.
func (n node) mark(unmasked bool, deter *[]bool) {
	if n.leaf {
		*deter = append(*deter, unmasked)
		return
	}
	// An operand of and is masked by another false one, of or by another
	// true one; that of not by none.
	absorbing := n.op == "or"
	for i, sub := range n.subs {
		masked := slices.ContainsFunc(slices.Delete(slices.Clone(n.subs), i, i+1), func(o node) bool { return o.value == absorbing })
		sub.mark(unmasked && !masked, deter)
	}
}

// GuardKey is the guard item that the leaf at path of the conjunct-th
// conjunct of the guard of the edge named by edge is v and determines the
// guard: "<edge> / conjunct <i> / <path> : true|false".
func GuardKey(edge cover.Key, conjunct int, path string, v bool) cover.Key {
	return cover.Key{Criterion: CriterionGuard, Item: fmt.Sprintf("%s / conjunct %d / %s : %t", edge.Item, conjunct, path, v)}
}

// guardKeys are the guard items of the edge named by edge, trees the truth
// structures of the conjuncts of its guard: GuardKey true, then false, for
// each leaf of each.
func guardKeys(edge cover.Key, trees []Tree) []cover.Key {
	var keys []cover.Key
	for i, t := range trees {
		for _, p := range LeafPaths(t) {
			for _, v := range []bool{true, false} {
				keys = append(keys, GuardKey(edge, i, p, v))
			}
		}
	}
	return keys
}
