// Package guardtree is the truth tree of a guard conjunct and the masking
// MC/DC decision of which of its leaves determine the guard.
package guardtree

import (
	"errors"
	"fmt"
	"slices"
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
// A value nil is a leaf not evaluated, as || and && short-circuit: it
// determines nothing, and an and or an or holding one is of the value its
// other operands decide alone. A conjunct whose values are Failed is
// false, its leaves determining nothing: the guard is false, the leaves of
// the other conjuncts determining it only as masking MC/DC says. An error is a guard its values leave of no
// value, a tree of no kind or of more than one, or values not one per
// leaf.
func Decide(trees []Tree, values [][]*bool) (bool, [][]bool, error) {
	if len(values) != len(trees) {
		return false, nil, fmt.Errorf("guardtree.Decide: values for %d conjuncts, not %d", len(values), len(trees))
	}
	var conjuncts []node
	for i, t := range trees {
		if err := t.valid(); err != nil {
			return false, nil, fmt.Errorf("guardtree.Decide: conjunct %d: %w", i, err)
		}
		if IsFailed(values[i]) {
			conjuncts = append(conjuncts, node{known: true, op: "failed", width: len(LeafPaths(t))})
			continue
		}
		if n := len(LeafPaths(t)); n != len(values[i]) {
			return false, nil, fmt.Errorf("guardtree.Decide: conjunct %d has %d leaves, but %d values", i, n, len(values[i]))
		}
		n, _ := evaluate(t, values[i])
		conjuncts = append(conjuncts, n)
	}
	n := combine("and", conjuncts)
	if !n.known {
		return false, nil, errors.New("guardtree.Decide: leaves not evaluated leave the guard of no value")
	}
	var deter []bool
	n.mark(true, &deter)
	out := make([][]bool, len(values))
	for i, t := range trees {
		k := len(LeafPaths(t))
		out[i], deter = deter[:k], deter[k:]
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

// node is a tree evaluated: its value, whether its leaves decide one
// (known), and its operands evaluated.
type node struct {
	value bool
	known bool
	leaf  bool
	op    string // "or", "and", "not" or "failed"
	width int    // the leaves of a failed conjunct
	subs  []node
}

// evaluate is t evaluated, its leaves taking the first values of flat in
// order, and the values of flat its leaves leave.
func evaluate(t Tree, flat []*bool) (node, []*bool) {
	if t.Leaf {
		n := node{known: flat[0] != nil, leaf: true}
		if n.known {
			n.value = *flat[0]
		}
		return n, flat[1:]
	}
	if t.Not != nil {
		sub, rest := evaluate(*t.Not, flat)
		return node{value: !sub.value, known: sub.known, op: "not", subs: []node{sub}}, rest
	}
	op, operands := "and", t.And
	if t.Or != nil {
		op, operands = "or", t.Or
	}
	subs := make([]node, len(operands))
	for i, o := range operands {
		subs[i], flat = evaluate(o, flat)
	}
	return combine(op, subs), flat
}

// combine is the and or the or, op, of subs: an operand of value
// absorbing, true of or, decides it alone.
func combine(op string, subs []node) node {
	absorbing := op == "or"
	n := node{op: op, value: !absorbing, known: true, subs: subs}
	absorbed := false
	for _, sub := range subs {
		n.known = n.known && sub.known
		absorbed = absorbed || sub.absorbs(absorbing)
	}
	if absorbed {
		n.value, n.known = absorbing, true
	}
	return n
}

// absorbs says whether n is known to be of the value absorbing.
func (n node) absorbs(absorbing bool) bool { return n.known && n.value == absorbing }

// mark appends to deter, per leaf of n in order, whether it determines the
// guard, unmasked saying whether n does; a node of no known value
// determines nothing.
func (n node) mark(unmasked bool, deter *[]bool) {
	unmasked = unmasked && n.known
	if n.op == "failed" {
		*deter = append(*deter, make([]bool, n.width)...)
		return
	}
	if n.leaf {
		*deter = append(*deter, unmasked)
		return
	}
	// An operand of and is masked by another false one, of or by another
	// true one; that of not by none.
	absorbing := n.op == "or"
	for i, sub := range n.subs {
		masked := slices.ContainsFunc(slices.Delete(slices.Clone(n.subs), i, i+1), func(o node) bool { return o.absorbs(absorbing) })
		sub.mark(unmasked && !masked, deter)
	}
}

// Failed is the values of a conjunct that failed with no value of its
// leaves, as reading what is missing fails a test: false, its leaves
// determining nothing. No tree has no leaf, so it is told from any values.
func Failed() []*bool { return []*bool{} }

// IsFailed is whether values are those of a failed conjunct (Failed).
func IsFailed(values []*bool) bool { return values != nil && len(values) == 0 }

// Leaf is a tree of one condition.
func Leaf() Tree { return Tree{Leaf: true} }

// Or is the disjunction of operands.
func Or(operands ...Tree) Tree { return Tree{Or: operands} }

// And is the conjunction of operands.
func And(operands ...Tree) Tree { return Tree{And: operands} }

// Not is the negation of t.
func Not(t Tree) Tree { return Tree{Not: &t} }

// Item is an item of the guard criterion of a guard (csdf/ircover): that
// the leaf Leaf (LeafPaths) of its conjunct Conjunct takes Value and
// determines the guard under masking MC/DC (Decide).
type Item struct {
	Conjunct int
	Leaf     string
	Value    bool
}

// Items are the items of the guard, the conjunction of trees: per
// conjunct in order, per leaf of it in the order of LeafPaths, true
// before false.
func Items(trees []Tree) []Item {
	var out []Item
	for c, t := range trees {
		for _, p := range LeafPaths(t) {
			out = append(out, Item{c, p, true}, Item{c, p, false})
		}
	}
	return out
}

// Determined are the items of the guard, the conjunction of trees, that
// its leaves cover: each leaf determining it, with its value. values are
// as a model's Leaves gives them: one per conjunct, nil of a conjunct not
// evaluated, as after a false one, Failed of one failing, else one per
// leaf as Decide takes them; anything else is an error.
func Determined(trees []Tree, values [][]*bool) ([]Item, error) {
	if len(values) != len(trees) {
		return nil, fmt.Errorf("guardtree.Determined: %d conjuncts valued, but the guard has %d", len(values), len(trees))
	}
	padded := make([][]*bool, len(trees))
	for c, t := range trees {
		if values[c] != nil {
			padded[c] = values[c]
			continue
		}
		padded[c] = make([]*bool, len(LeafPaths(t)))
	}
	_, deter, err := Decide(trees, padded)
	if err != nil {
		return nil, fmt.Errorf("guardtree.Determined: %w", err)
	}
	var out []Item
	for c, t := range trees {
		for k, p := range LeafPaths(t) {
			if deter[c][k] {
				out = append(out, Item{Conjunct: c, Leaf: p, Value: *padded[c][k]})
			}
		}
	}
	return out, nil
}
