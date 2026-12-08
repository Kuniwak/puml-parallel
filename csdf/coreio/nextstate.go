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
	start := fmt.Sprintf("line %d: the start edge to %s", d.InitLine, d.Init)
	post, err := applyOf(d.InitPost, outputs(d.Vars[d.Init], nil, nil), start, true)
	if err != nil {
		return err
	}
	d.InitPost = post
	for i, e := range d.Edges {
		post, err := applyOf(e.Post, outputs(d.Vars[e.Dst], d.Vars[e.Src], e.Event.Fields), fmt.Sprintf("line %d: %s", e.Line, e.Name()), false)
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
	name, bound, err := clause.FirstBoundHole(a)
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

// elaborateController turns each post of the controller of p, a promotion
// in next-state-func mode, into the apply it means, as elaborate does, each
// key bound to a variable of the controller's target mode: the maps are
// not the controller's to write (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
// initLine is the line of the global start edge.
func elaborateController(p *core.Promotion, initLine int) error {
	post, err := applyOf(p.InitPost, outputs(p.Vars[p.Init], nil, nil), fmt.Sprintf("line %d: the start edge to %s", initLine, p.Init), true)
	if err != nil {
		return err
	}
	p.InitPost = post
	for i, e := range p.Edges {
		post, err := applyOf(e.Post, outputs(p.Vars[e.Dst], p.Vars[e.Src], e.Event.Fields), fmt.Sprintf("line %d: %s", e.Line, e.Name()), false)
		if err != nil {
			return err
		}
		p.Edges[i].Post = post
	}
	return nil
}
