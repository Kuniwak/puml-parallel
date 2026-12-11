package coreio

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// Elaborate turns each post of d, a diagram in next-state-func mode, into
// the apply it means (docs/NEXT_STATE_FUNCTIONS.md, Its internal form): its
// atom, each key of a returned record bound to a variable of the target,
// in the order the target declares them, then to each sent field of the
// event naming no state variable; of a promoted diagram, the keys are the
// controller's variables, never a map, and a post that is a next-state
// term of promotion has its apply rebuilt from its family
// (ElaborateTerm). An omitted post stays omitted: it is the identity
// (core.Diagram.Identity).
// The hints bound to each edge, of hinted, go into its apply (hintsOf).
// A post that is not one atom, or that reads a primed or a bound hole, is
// refused, naming its edge; so is a start edge's post reading any hole.
func Elaborate(d *core.Diagram, hinted Hinted) error {
	own := func(state string) []string { return d.OwnVars(state) }
	return elaboratePosts(d.Init, core.First(d.InitDrawn).Line, &d.InitPost, d.Edges, own, d.Vars, d.Families, hinted)
}

// Hinted are the hint lines bound to the edges of a diagram
// (csdf.EdgeHints): Init, the start edge's, and Edges, each edge's by its
// index, an edge past its end having none.
type Hinted struct {
	Init  csdf.Hints
	Edges []csdf.Hints
}

// edge is the hints of the edge at the index i.
func (h Hinted) edge(i int) csdf.Hints {
	if i < len(h.Edges) {
		return h.Edges[i]
	}
	return csdf.Hints{}
}

// elaboratePosts turns the start post, to init at the line initLine, and
// the post of each of edges into the apply it means, its keys the
// variables own gives of the target, its sent fields those naming no
// variable of vars of the source, its hints those of hinted; a post that
// is one next-state term of promotion is read by ElaborateTerm, of the
// families.
func elaboratePosts(init string, initLine int, initPost *clause.And, edges []core.Edge, own func(string) []string, vars map[string][]string, families []core.FamilyStates, hinted Hinted) error {
	start := ends{edge: fmt.Sprintf("line %d: the start edge to %s", initLine, init), dst: own(init)}
	post, err := applyOf(*initPost, outputs(own(init), nil, nil), start, hinted.Init, true)
	if err != nil {
		return err
	}
	*initPost = post
	for i, e := range edges {
		if t, ok := clause.OnePromote(e.Post); ok {
			post, err = ElaborateTerm(families, t, e, hinted.edge(i))
		} else {
			at := ends{edge: fmt.Sprintf("line %d: %s", core.First(e.Drawn).Line, e.Name()), src: vars[e.Src], dst: own(e.Dst)}
			post, err = applyOf(e.Post, outputs(own(e.Dst), vars[e.Src], e.Event.Fields), at, hinted.edge(i), false)
		}
		if err != nil {
			return err
		}
		edges[i].Post = post
	}
	return nil
}

// ElaborateTerm is the post of e, the one next-state term t promotion
// wrote (docs/NEXT_STATE_FUNCTIONS.md, Promotion), read back: the apply
// its body is and the local names it binds rebuilt from the family of its
// map among families, the keys the variables of its target, then the sent
// fields of e naming none of its variables; a body omitted stays omitted,
// the identity, and a remove is as it is; the hints bound to e go into the
// apply, in the names of the family. A term of no family's map is
// refused, naming e.
func ElaborateTerm(families []core.FamilyStates, t clause.Promote, e core.Edge, hints csdf.Hints) (clause.And, error) {
	edge := fmt.Sprintf("line %d: %s", core.First(e.Drawn).Line, e.Name())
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
	at := ends{edge: edge, src: f.Vars[t.Source], dst: f.Vars[t.Target]}
	body, err := applyOf(t.Body, outputs(f.Vars[t.Target], f.Vars[t.Source], e.Event.Fields), at, hints, false)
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

// ends are what an edge's hints are judged against: edge, naming the
// edge, and the state variables of its source, src, and of its target,
// dst.
type ends struct {
	edge     string
	src, dst []string
}

// applyOf is the apply of post, the post of the edge at names, binding
// out, holding hints; none when post is omitted.
func applyOf(post clause.And, out []clause.Output, at ends, hints csdf.Hints, start bool) (clause.And, error) {
	edge := at.edge
	if len(post.Conjuncts) == 0 {
		if !hints.IsEmpty() {
			return clause.And{}, fmt.Errorf("%s: the hint at line %d is on an edge with no post, which is the identity already", edge, hints.Lines()[0])
		}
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
	apply := clause.Apply{Post: a, Out: out}
	if err := withHints(&apply, at, hints); err != nil {
		return clause.And{}, fmt.Errorf("%s: %w", edge, err)
	}
	return clause.And{Conjuncts: []clause.Formula{apply}}, nil
}

// withHints puts hints, bound to the edge at, into a, an apply holding
// its post and its keys. Refused, naming the line: an unchanged variable
// or either variable of a copy that is not a state variable of both ends
// of the edge or that the post does not read as a hole; a key of reads
// that a does not bind, or a hole of reads that the post does not read
// (docs/NEXT_STATE_FUNCTIONS.md, unchanged and copies).
func withHints(a *clause.Apply, at ends, hints csdf.Hints) error {
	holes := map[string]bool{}
	for _, t := range a.Post.Args() {
		if v, ok := t.(clause.Free); ok && !v.Primed {
			holes[v.Name] = true
		}
	}
	stateVar := func(line int, marker string, v csdf.Var) (clause.Term, error) {
		name := string(v)
		if !slices.Contains(at.src, name) || !slices.Contains(at.dst, name) {
			return nil, fmt.Errorf("the %s line at line %d names %s, which is not a state variable of both the source and the target of the edge", marker, line, name)
		}
		if !holes[name] {
			return nil, fmt.Errorf("the %s line at line %d names %s, which the post does not read as $%s", marker, line, name, name)
		}
		return clause.Free{Name: name}, nil
	}
	for _, v := range hints.Unchanged {
		t, err := stateVar(hints.UnchangedLine, cst.UnchangedMarker, v)
		if err != nil {
			return err
		}
		a.Unchanged = append(a.Unchanged, t)
	}
	for _, c := range hints.Copies {
		to, err := stateVar(hints.CopiesLine, cst.CopiesMarker, c.To)
		if err != nil {
			return err
		}
		from, err := stateVar(hints.CopiesLine, cst.CopiesMarker, c.From)
		if err != nil {
			return err
		}
		a.Copies = append(a.Copies, clause.Copy{To: to, From: from})
	}
	for _, r := range hints.Reads {
		if !slices.ContainsFunc(a.Out, func(o clause.Output) bool { return o.Key == r.Key }) {
			return fmt.Errorf("the %s line at line %d names the key %s, which is no key of the edge's records", cst.ReadsMarker, hints.ReadsLine, r.Key)
		}
		read := clause.Read{Key: r.Key}
		for _, h := range r.Holes {
			if !holes[string(h)] {
				return fmt.Errorf("the %s line at line %d names $%s, which is no hole of the post", cst.ReadsMarker, hints.ReadsLine, h)
			}
			read.Holes = append(read.Holes, clause.Free{Name: string(h)})
		}
		a.Reads = append(a.Reads, read)
	}
	return nil
}

// ElaborateController turns each post of the controller of p, a promotion
// in next-state-func mode, into the apply it means, as Elaborate does, each
// key bound to a variable of the controller's target mode: the maps are
// not the controller's to write (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
// initLine is the line of the global start edge.
func ElaborateController(p *core.Promotion, initLine int, hinted Hinted) error {
	own := func(state string) []string { return p.Vars[state] }
	return elaboratePosts(p.Init, initLine, &p.InitPost, p.Edges, own, p.Vars, nil, hinted)
}
