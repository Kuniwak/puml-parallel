// Package guardtrees asks a glue for the truth structures of the guards of
// a diagram, as csdf/ircover takes them for the guard criterion.
package guardtrees

import (
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// NoBoundariesError is a glue that does not answer boundaries, which the
// guard criterion needs: Language names it.
type NoBoundariesError struct{ Language string }

func (e *NoBoundariesError) Error() string {
	return fmt.Sprintf("the %s glue does not answer boundaries, which the guard criterion needs", e.Language)
}

// CheckGlue says whether the glue g names can answer the guard criterion
// before it is started: the Go glue, which answers no boundaries, is a
// *NoBoundariesError; a glue command is asked by Trees.
func CheckGlue(g csdfbmc.RenderingGlue) error {
	if g.Go {
		return &NoBoundariesError{Language: "Go"}
	}
	return nil
}

// TreesFromGlue are Trees as the glue of d's language among those g names
// answers them (csdfbmc.ClientOf), given env and stderr, and closed after. A glue CheckGlue refuses, and one that does not start,
// are an error.
func TreesFromGlue(g csdfbmc.RenderingGlue, env func(string) string, stderr io.Writer, d *core.Diagram) ([][]guardtree.Tree, []string, error) {
	if err := CheckGlue(g); err != nil {
		return nil, nil, err
	}
	language := ""
	if d.Language != nil {
		language = d.Language.Name
	}
	c, closeGlue, err := csdfbmc.ClientOf(g, language, env, stderr)
	if err != nil {
		return nil, nil, err
	}
	defer closeGlue()
	return Trees(c, d)
}

// Trees are, per edge of d, the truth structures of the conjuncts of its
// guard as c answers them, a conjunct c does not read one leaf; and
// warnings, one per conjunct that is no atom, such as an ∃, which is one
// leaf not asked of c, for each edge identical ones counting once. An error
// is a glue that does not answer boundaries, or that answered with an
// error.
func Trees(c *glue.Client, d *core.Diagram) ([][]guardtree.Tree, []string, error) {
	if !c.Supports("boundaries") {
		return nil, nil, &NoBoundariesError{Language: c.Language()}
	}
	items := ircover.New(d)
	var warnings []string
	guards := make([][]guardtree.Tree, len(d.Edges))
	for i, e := range d.Edges {
		for j, f := range e.Guard.Conjuncts {
			a, ok := f.(clause.Atom)
			if !ok {
				if firstOf(items, i) == i {
					warnings = append(warnings, fmt.Sprintf("conjunct %d of the guard of edge %q is not an atom: one leaf, not asked of the glue", j, items.EdgeKey(i).Item))
				}
				guards[i] = append(guards[i], guardtree.Tree{Leaf: true})
				continue
			}
			t, err := atomTree(c, a)
			if err != nil {
				return nil, nil, fmt.Errorf("guardtrees.Trees: %w", err)
			}
			guards[i] = append(guards[i], t)
		}
	}
	return guards, warnings, nil
}

// firstOf is the index of the first edge whose item is that of the i-th.
func firstOf(items *ircover.Items, i int) int {
	for j := 0; j < i; j++ {
		if items.EdgeKey(j) == items.EdgeKey(i) {
			return j
		}
	}
	return i
}

// atomTree is the truth structure of the guard atom a as c answers it: one
// leaf for an atom c does not read.
func atomTree(c *glue.Client, a clause.Atom) (guardtree.Tree, error) {
	leaf := guardtree.Tree{Leaf: true}
	w, _, err := clause.Wire(a)
	if err != nil {
		return guardtree.Tree{}, fmt.Errorf("guardtrees.atomTree: %w", err)
	}
	t, err := c.Boundaries(w)
	if err != nil {
		return guardtree.Tree{}, fmt.Errorf("guardtrees.atomTree: %w", err)
	}
	if t == nil {
		return leaf, nil
	}
	return fromGlue(*t), nil
}

// fromGlue is the truth structure t, as a glue answers it, without the
// points of its leaves.
func fromGlue(t glue.Tree) guardtree.Tree {
	subs := func(ts []glue.Tree) []guardtree.Tree {
		var out []guardtree.Tree
		for _, s := range ts {
			out = append(out, fromGlue(s))
		}
		return out
	}
	out := guardtree.Tree{Or: subs(t.Or), And: subs(t.And), Leaf: t.Leaf != nil}
	if t.Not != nil {
		n := fromGlue(*t.Not)
		out.Not = &n
	}
	return out
}
