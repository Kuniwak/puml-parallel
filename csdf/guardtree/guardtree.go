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

// ConjunctStatus is how far a guard evaluated a conjunct of it; the zero
// status is none, which Decide refuses.
type ConjunctStatus int

const (
	// NotEvaluated is a conjunct the guard did not reach, as after a false
	// one: its leaves are of no value and determine nothing.
	NotEvaluated ConjunctStatus = iota + 1
	// Failed is a conjunct that failed before any value of its leaves, as
	// reading what is missing fails a test: false, its leaves determining
	// nothing.
	Failed
	// Evaluated is a conjunct whose leaves have values, one per leaf.
	Evaluated
)

// statusNames are the names of the statuses, as text writes them.
var statusNames = map[ConjunctStatus]string{NotEvaluated: "not-evaluated", Failed: "failed", Evaluated: "evaluated"}

// String is the name of s: "not-evaluated", "failed" or "evaluated".
func (s ConjunctStatus) String() string {
	if name, ok := statusNames[s]; ok {
		return name
	}
	return fmt.Sprintf("ConjunctStatus(%d)", int(s))
}

// MarshalText is the name of s; a status of none is an error.
func (s ConjunctStatus) MarshalText() ([]byte, error) {
	name, ok := statusNames[s]
	if !ok {
		return nil, fmt.Errorf("guardtree: no status %d", int(s))
	}
	return []byte(name), nil
}

// UnmarshalText reads a status by its name, refusing any other text.
func (s *ConjunctStatus) UnmarshalText(text []byte) error {
	for status, name := range statusNames {
		if name == string(text) {
			*s = status
			return nil
		}
	}
	return fmt.Errorf("guardtree: no status named %q", text)
}

// Conjunct is the evaluation of a conjunct of a guard: its Status and, of
// one Evaluated, the value of each of its leaves in the order of
// LeafPaths, nil of a leaf not evaluated, as || and && short-circuit.
type Conjunct struct {
	Status ConjunctStatus `json:"status"`
	Leaves []*bool        `json:"leaves"`
}

// EvaluatedOf is the conjunct Evaluated whose leaves are of leaves.
func EvaluatedOf(leaves ...*bool) Conjunct { return Conjunct{Status: Evaluated, Leaves: leaves} }

// Decide is the value of a guard, the conjunction of trees, its conjuncts
// evaluated as conjuncts say (conjuncts[i] that of trees[i]), and per leaf
// whether it determines the value under masking MC/DC: every and above it
// has its other operands true, and every or above it false. A leaf of no
// value, of a conjunct NotEvaluated or nil in one Evaluated, determines
// nothing, and an and or an or holding one is of the value its other
// operands decide alone. A conjunct Failed is false, its leaves
// determining nothing. An error is a guard its conjuncts leave of no
// value, a tree of no kind or of more than one, a conjunct of no status,
// or one Evaluated
// whose leaves are not one per leaf of its tree.
func Decide(trees []Tree, conjuncts []Conjunct) (bool, [][]bool, error) {
	if len(conjuncts) != len(trees) {
		return false, nil, fmt.Errorf("guardtree.Decide: %d conjuncts evaluated, but the guard has %d", len(conjuncts), len(trees))
	}
	nodes := make([]node, len(trees))
	for i, t := range trees {
		if err := t.valid(); err != nil {
			return false, nil, fmt.Errorf("guardtree.Decide: conjunct %d: %w", i, err)
		}
		n := len(LeafPaths(t))
		switch c := conjuncts[i]; c.Status {
		case NotEvaluated:
			nodes[i], _ = evaluate(t, make([]*bool, n))
		case Failed:
			unvalued, _ := evaluate(t, make([]*bool, n))
			nodes[i] = node{kind: failedNode, known: true, subs: []node{unvalued}}
		case Evaluated:
			if n != len(c.Leaves) {
				return false, nil, fmt.Errorf("guardtree.Decide: conjunct %d has %d leaves, but %d values", i, n, len(c.Leaves))
			}
			nodes[i], _ = evaluate(t, c.Leaves)
		default:
			return false, nil, fmt.Errorf("guardtree.Decide: conjunct %d of no status %d", i, c.Status)
		}
	}
	n := combine(andNode, nodes)
	if !n.known {
		return false, nil, errors.New("guardtree.Decide: leaves not evaluated leave the guard of no value")
	}
	var deter []bool
	n.mark(true, &deter)
	out := make([][]bool, len(trees))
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

// nodeKind is the kind of a node.
type nodeKind int

const (
	leafNode nodeKind = iota
	orNode
	andNode
	notNode
	// failedNode is a conjunct Failed: false, its one operand its tree of
	// no leaf valued.
	failedNode
)

// node is a tree evaluated: its kind, its value, whether its leaves
// decide one (known), and its operands evaluated.
type node struct {
	kind  nodeKind
	value bool
	known bool
	subs  []node
}

// evaluate is t evaluated, its leaves taking the first values of flat in
// order, and the values of flat its leaves leave.
func evaluate(t Tree, flat []*bool) (node, []*bool) {
	if t.Leaf {
		n := node{kind: leafNode, known: flat[0] != nil}
		if n.known {
			n.value = *flat[0]
		}
		return n, flat[1:]
	}
	if t.Not != nil {
		sub, rest := evaluate(*t.Not, flat)
		return node{kind: notNode, value: !sub.value, known: sub.known, subs: []node{sub}}, rest
	}
	kind, operands := andNode, t.And
	if t.Or != nil {
		kind, operands = orNode, t.Or
	}
	subs := make([]node, len(operands))
	for i, o := range operands {
		subs[i], flat = evaluate(o, flat)
	}
	return combine(kind, subs), flat
}

// combine is the and or the or, kind, of subs: an operand of value
// absorbing, true of or, decides it alone.
func combine(kind nodeKind, subs []node) node {
	absorbing := kind == orNode
	n := node{kind: kind, value: !absorbing, known: true, subs: subs}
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
// guard, unmasked saying whether n does; a node of no known value, and
// the leaves of a failed conjunct, determine nothing.
func (n node) mark(unmasked bool, deter *[]bool) {
	unmasked = unmasked && n.known
	switch n.kind {
	case leafNode:
		*deter = append(*deter, unmasked)
	case failedNode, notNode:
		n.subs[0].mark(unmasked && n.kind == notNode, deter)
	default:
		// An operand of and is masked by another false one, of or by
		// another true one.
		absorbing := n.kind == orNode
		for i, sub := range n.subs {
			masked := slices.ContainsFunc(slices.Delete(slices.Clone(n.subs), i, i+1), func(o node) bool { return o.absorbs(absorbing) })
			sub.mark(unmasked && !masked, deter)
		}
	}
}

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
// its conjuncts, as a model's Leaves gives them, cover: each leaf
// determining it, with its value (Decide).
func Determined(trees []Tree, conjuncts []Conjunct) ([]Item, error) {
	_, deter, err := Decide(trees, conjuncts)
	if err != nil {
		return nil, fmt.Errorf("guardtree.Determined: %w", err)
	}
	var out []Item
	for c, t := range trees {
		for k, p := range LeafPaths(t) {
			if deter[c][k] {
				out = append(out, Item{Conjunct: c, Leaf: p, Value: *conjuncts[c].Leaves[k]})
			}
		}
	}
	return out, nil
}
