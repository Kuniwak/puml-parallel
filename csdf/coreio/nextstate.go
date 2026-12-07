package coreio

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// elaborate turns each post of d, a diagram in next-state-func mode, into
// the apply it means (docs/NEXT_STATE_FUNCTIONS.md, Its internal form): its
// atom, each key of a returned record bound to a variable of the target,
// in the order the target declares them, then to each sent field of the
// event naming no state variable. An omitted post stays omitted: it is the
// identity (core.Diagram.Identity). A post that is not one atom, or that
// reads a primed or a bound hole, is refused, naming its edge; so is a
// start edge's post reading any hole.
func elaborate(d *core.Diagram) error {
	start := fmt.Sprintf("line %d: the start edge to %s", core.First(d.InitDrawn).Line, d.Init)
	post, err := applyOf(d.InitPost, outputs(d.Vars[d.Init], nil, nil), start, true)
	if err != nil {
		return err
	}
	d.InitPost = post
	for i, e := range d.Edges {
		post, err := applyOf(e.Post, outputs(d.Vars[e.Dst], d.Vars[e.Src], e.Event.Fields), fmt.Sprintf("line %d: %s", core.First(e.Drawn).Line, e.Name()), false)
		if err != nil {
			return err
		}
		d.Edges[i].Post = post
	}
	return nil
}

// outputs binds a key per variable of dst, after the step, then per sent
// field of fields naming no variable of src or dst.
func outputs(dst, src []string, fields []core.Field) []clause.Output {
	var out []clause.Output
	for _, v := range dst {
		out = append(out, clause.Output{Var: clause.Free{Name: v, Primed: true}, Key: v})
	}
	for _, f := range fields {
		if f.Send && !slices.Contains(dst, f.Name) && !slices.Contains(src, f.Name) {
			out = append(out, clause.Output{Var: clause.Free{Name: f.Name}, Key: f.Name})
		}
	}
	return out
}

// applyOf is the apply of post, the post of the edge edge names, binding
// out; none when post is omitted.
func applyOf(post clause.And, out []clause.Output, edge string, start bool) (clause.And, error) {
	if len(post.Conjuncts) == 0 {
		return post, nil
	}
	a, ok := post.Conjuncts[0].(clause.Atom)
	if len(post.Conjuncts) > 1 || !ok {
		return clause.And{}, fmt.Errorf("%s: a next-state function is one atom of the glue's language, and its post is not: a conjunction or a construct", edge)
	}
	name, bound, err := boundHole(a)
	if err != nil {
		return clause.And{}, fmt.Errorf("%s: %w", edge, err)
	}
	if bound {
		return clause.And{}, fmt.Errorf("%s: a next-state function reads the state before the step and the event, and its post binds ?%s", edge, name)
	}
	for _, t := range a.Args() {
		v, ok := t.(clause.Free)
		if !ok {
			continue
		}
		if start {
			return clause.And{}, fmt.Errorf("%s: a next-state function of the start reads nothing, there being no state before it, and its post reads %s", edge, clause.FreeName(v))
		}
		if v.Primed {
			return clause.And{}, fmt.Errorf("%s: a next-state function reads the state before the step, and its post reads %s', a variable after it", edge, v.Name)
		}
	}
	return clause.And{Conjuncts: []clause.Formula{clause.Apply{Post: a, Out: out}}}, nil
}

// boundHole is the name of the first bound hole ?name a's text writes, ok
// false when it writes none.
func boundHole(a clause.Atom) (string, bool, error) {
	w, terms, err := clause.Wire(a)
	if err != nil {
		return "", false, err
	}
	_, cut := clause.CutBoundHoles(w, terms, clause.EveryName)
	for _, t := range cut[len(terms):] {
		if name, _, ok := clause.BoundHoleOf(t); ok {
			return name, true, nil
		}
	}
	return "", false, nil
}
