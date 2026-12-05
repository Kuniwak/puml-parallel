package ircover

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/cover"
)

// Tree is the truth structure of a guard conjunct: exactly one of Or, And,
// Not and Leaf is set, a Leaf being one of its conditions. Each occurrence
// of a condition is a leaf of its own, one written twice two leaves, so
// judging a guard needs a value per occurrence.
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
// An error is a tree of no kind or of more than one, or values not one per
// leaf.
func Decide(trees []Tree, values [][]bool) (bool, [][]bool, error) {
	if len(values) != len(trees) {
		return false, nil, fmt.Errorf("ircover.Decide: values for %d conjuncts, not %d", len(values), len(trees))
	}
	var flat []bool
	for i, t := range trees {
		if err := t.valid(); err != nil {
			return false, nil, fmt.Errorf("ircover.Decide: conjunct %d: %w", i, err)
		}
		if n := len(LeafPaths(t)); n != len(values[i]) {
			return false, nil, fmt.Errorf("ircover.Decide: conjunct %d has %d leaves, but %d values", i, n, len(values[i]))
		}
		flat = append(flat, values[i]...)
	}
	n, _ := evaluate(Tree{And: trees}, flat)
	deter := make([]bool, 0, len(flat))
	n.mark(true, &deter)
	out := make([][]bool, len(values))
	for i, vs := range values {
		out[i], deter = deter[:len(vs)], deter[len(vs):]
	}
	return n.value, out, nil
}

// valid says why t is not a tree, or nil: each node is exactly one of a
// leaf, a not, and an or or an and of operands.
func (t Tree) valid() error {
	kinds := 0
	for _, k := range []bool{len(t.Or) > 0, len(t.And) > 0, t.Not != nil, t.Leaf} {
		if k {
			kinds++
		}
	}
	if kinds != 1 {
		return errors.New("a tree is one of or, and, not and leaf")
	}
	for _, sub := range slices.Concat(t.Or, t.And) {
		if err := sub.valid(); err != nil {
			return err
		}
	}
	if t.Not != nil {
		return t.Not.valid()
	}
	return nil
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
