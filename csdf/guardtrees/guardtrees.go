// Package guardtrees asks a glue for the truth structures of the guards of
// a diagram, as csdf/ircover takes them for the guard criterion.
package guardtrees

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
)

// Trees are, per edge of d, the truth structures of the conjuncts of its
// guard as c answers them, a conjunct c does not read or that is no atom
// one leaf; an error is a glue that does not answer boundaries, or that
// answered with an error.
func Trees(c *glue.Client, d *core.Diagram) ([][]ircover.Tree, error) {
	if !c.Supports("boundaries") {
		return nil, fmt.Errorf("the %s glue does not answer boundaries, which the guard criterion needs", c.Language())
	}
	guards := make([][]ircover.Tree, len(d.Edges))
	for i, e := range d.Edges {
		for _, f := range e.Guard.Conjuncts {
			t, err := conjunctTree(c, f)
			if err != nil {
				return nil, fmt.Errorf("guardtrees.Trees: %w", err)
			}
			guards[i] = append(guards[i], t)
		}
	}
	return guards, nil
}

// conjunctTree is the truth structure of the guard conjunct f as c answers
// it: one leaf for a conjunct that is no atom or that c does not read.
func conjunctTree(c *glue.Client, f clause.Formula) (ircover.Tree, error) {
	leaf := ircover.Tree{Leaf: true}
	a, ok := f.(clause.Atom)
	if !ok {
		return leaf, nil
	}
	w, _, err := clause.Wire(a)
	if err != nil {
		return ircover.Tree{}, fmt.Errorf("guardtrees.conjunctTree: %w", err)
	}
	t, err := c.Boundaries(w)
	if err != nil {
		return ircover.Tree{}, fmt.Errorf("guardtrees.conjunctTree: %w", err)
	}
	if t == nil {
		return leaf, nil
	}
	return fromGlue(*t), nil
}

// fromGlue is the truth structure t, as a glue answers it, without the
// points of its leaves.
func fromGlue(t glue.Tree) ircover.Tree {
	subs := func(ts []glue.Tree) []ircover.Tree {
		var out []ircover.Tree
		for _, s := range ts {
			out = append(out, fromGlue(s))
		}
		return out
	}
	out := ircover.Tree{Or: subs(t.Or), And: subs(t.And), Leaf: t.Leaf != nil}
	if t.Not != nil {
		n := fromGlue(*t.Not)
		out.Not = &n
	}
	return out
}
