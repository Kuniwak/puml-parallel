package coreio

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// elaborate turns each post of d, a diagram in next-state-func mode, into
// the apply it means (docs/NEXT_STATE_FUNCTIONS.md, Its internal form): its
// atom, each key of a returned record bound to a variable of the target,
// in the order the target declares them, then to each sent field of the
// event naming no state variable; of a promoted diagram, the keys are the
// controller's variables, never a map, and a post that is a next-state
// term of promotion has its apply rebuilt from its family (termOf). An
// omitted post stays omitted: it is the identity (core.Diagram.Identity). A post that is not one atom, or that
// reads a primed or a bound hole, is refused, naming its edge; so is a
// start edge's post reading any hole.
func elaborate(d *core.Diagram) error {
	start := fmt.Sprintf("line %d: the start edge to %s", d.InitLine, d.Init)
	own := func(state string) []string { return unpromoted(d.Families, d.Vars[state]) }
	post, err := applyOf(d.InitPost, outputs(own(d.Init), nil, nil), start, true)
	if err != nil {
		return err
	}
	d.InitPost = post
	for i, e := range d.Edges {
		edge := fmt.Sprintf("line %d: %s", e.Line, e.Name())
		post, err := termOf(d.Families, e, edge)
		if errors.Is(err, errNoTerm) {
			post, err = applyOf(e.Post, outputs(own(e.Dst), d.Vars[e.Src], e.Event.Fields), edge, false)
		}
		if err != nil {
			return err
		}
		d.Edges[i].Post = post
	}
	return nil
}

// unpromoted are vars but the maps of families, which a next-state
// function of a promoted diagram's controller never returns
// (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
func unpromoted(families []core.FamilyStates, vars []string) []string {
	return slices.DeleteFunc(slices.Clone(vars), func(v string) bool {
		return slices.ContainsFunc(families, func(f core.FamilyStates) bool { return f.Map == v })
	})
}

// errNoTerm says a post is no next-state term of promotion.
var errNoTerm = errors.New("no next-state term")

// termOf is the post of e, the one next-state term promotion wrote
// (docs/NEXT_STATE_FUNCTIONS.md, Promotion), with the apply its body is
// and the local names it binds rebuilt from the family of its map: the
// keys the variables of its target, then the sent fields of e naming none
// of its variables. A post that is no such term is errNoTerm.
func termOf(families []core.FamilyStates, e core.Edge, edge string) (clause.And, error) {
	if len(e.Post.Conjuncts) != 1 {
		return clause.And{}, errNoTerm
	}
	t, ok := e.Post.Conjuncts[0].(clause.Promote)
	if !ok {
		return clause.And{}, errNoTerm
	}
	m, ok := t.Map.(clause.Free)
	i := slices.IndexFunc(families, func(f core.FamilyStates) bool { return ok && f.Map == m.Name })
	if i < 0 {
		return clause.And{}, fmt.Errorf("%s: a %s of %v, which is no map of a family", edge, t.Op, t.Map)
	}
	f := families[i]
	if t.Op == clause.OpRemove {
		return e.Post, nil
	}
	t.Locals = nil
	for _, s := range []string{t.Source, t.Target} {
		for _, v := range f.Vars[s] {
			if !slices.Contains(t.Locals, v) {
				t.Locals = append(t.Locals, v)
			}
		}
	}
	body, err := applyOf(t.Body, outputs(f.Vars[t.Target], f.Vars[t.Source], e.Event.Fields), edge, false)
	if err != nil {
		return clause.And{}, err
	}
	t.Body = body
	return clause.And{Conjuncts: []clause.Formula{t}}, nil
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
