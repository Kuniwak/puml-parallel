package coreio

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Elaborate turns each post of d, a diagram in next-state-func mode, into
// the apply it means (docs/NEXT_STATE_FUNCTIONS.md, Its internal form): its
// atom, each key of a returned record bound to a variable of the target,
// in the order the target declares them, then to each sent field of the
// event naming no state variable; of a promoted diagram, the keys are the
// controller's variables, never a map, and a post that is a next-state
// term of promotion has its apply rebuilt from its family (termOf). An
// omitted post stays omitted: it is the identity (core.Diagram.Identity).
// A post that is not one atom, or that reads a primed or a bound hole, is
// refused, naming its edge; so is a start edge's post reading any hole.
func Elaborate(d *core.Diagram) error {
	own := func(state string) []string { return unpromoted(d.Families, d.Vars[state]) }
	return elaboratePosts(d.Init, core.First(d.InitDrawn).Line, &d.InitPost, d.Edges, own, d.Vars, d.Families)
}

// elaboratePosts turns the start post, to init at the line initLine, and
// the post of each of edges into the apply it means, its keys the
// variables own gives of the target, its sent fields those naming no
// variable of vars of the source; a post that is one next-state term of
// promotion is read by termOf, of the families.
func elaboratePosts(init string, initLine int, initPost *clause.And, edges []core.Edge, own func(string) []string, vars map[string][]string, families []core.FamilyStates) error {
	post, err := applyOf(*initPost, outputs(own(init), nil, nil), fmt.Sprintf("line %d: the start edge to %s", initLine, init), true)
	if err != nil {
		return err
	}
	*initPost = post
	for i, e := range edges {
		edge := fmt.Sprintf("line %d: %s", core.First(e.Drawn).Line, e.Name())
		if t, ok := oneTerm(e.Post); ok {
			post, err = termOf(families, t, e, edge)
		} else {
			post, err = applyOf(e.Post, outputs(own(e.Dst), vars[e.Src], e.Event.Fields), edge, false)
		}
		if err != nil {
			return err
		}
		edges[i].Post = post
	}
	return nil
}

// oneTerm is the next-state term post is, when it is one.
func oneTerm(post clause.And) (clause.Promote, bool) {
	if len(post.Conjuncts) != 1 {
		return clause.Promote{}, false
	}
	t, ok := post.Conjuncts[0].(clause.Promote)
	return t, ok
}

// unpromoted are vars but the maps of families, which a next-state
// function of a promoted diagram's controller never returns
// (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
func unpromoted(families []core.FamilyStates, vars []string) []string {
	return slices.DeleteFunc(slices.Clone(vars), func(v string) bool {
		return slices.ContainsFunc(families, func(f core.FamilyStates) bool { return f.Map == v })
	})
}

// termOf is the post of e, the one next-state term promotion wrote
// (docs/NEXT_STATE_FUNCTIONS.md, Promotion), with the apply its body is
// and the local names it binds rebuilt from the family of its map: the
// keys the variables of its target, then the sent fields of e naming none
// of its variables.
func termOf(families []core.FamilyStates, t clause.Promote, e core.Edge, edge string) (clause.And, error) {
	m, ok := t.Map.(clause.Free)
	i := slices.IndexFunc(families, func(f core.FamilyStates) bool { return ok && f.Map == m.Name })
	if i < 0 {
		printed, err := clause.PrintTerm(t.Map)
		if err != nil {
			return clause.And{}, fmt.Errorf("%s: a %s of no map of a family: %w", edge, t.Op, err)
		}
		return clause.And{}, fmt.Errorf("%s: a %s of %s, which is no map of a family", edge, t.Op, printed)
	}
	f := families[i]
	if t.Op == clause.OpRemove {
		return e.Post, nil
	}
	t.Locals = f.Locals(t.Source, t.Target)
	body, err := applyOf(t.Body, outputs(f.Vars[t.Target], f.Vars[t.Source], e.Event.Fields), edge, false)
	if err != nil {
		return clause.And{}, err
	}
	t.Body = body
	return clause.And{Conjuncts: []clause.Formula{t}}, nil
}

// ElaborateTerm is the post of e, the one next-state term t promotion
// wrote (docs/NEXT_STATE_FUNCTIONS.md, Promotion), read back: the apply
// its body is and the local names it binds rebuilt from the family of its
// map among families, the keys the variables of its target, then the sent
// fields of e naming none of its variables; a body omitted stays omitted,
// the identity, and a remove is as it is. A term of no family's map is
// refused, naming e.
func ElaborateTerm(families []core.FamilyStates, t clause.Promote, e core.Edge) (clause.And, error) {
	return termOf(families, t, e, fmt.Sprintf("line %d: %s", core.First(e.Drawn).Line, e.Name()))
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
// in next-state-func mode, into the apply it means, as Elaborate does, each
// key bound to a variable of the controller's target mode: the maps are
// not the controller's to write (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
// initLine is the line of the global start edge.
func elaborateController(p *core.Promotion, initLine int) error {
	own := func(state string) []string { return p.Vars[state] }
	return elaboratePosts(p.Init, initLine, &p.InitPost, p.Edges, own, p.Vars, nil)
}
