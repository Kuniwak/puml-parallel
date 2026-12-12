package coreio

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// Elaborate reads each post of d, a diagram in next-state-func mode, as
// the edge's atom called as a transition function
// (docs/NEXT_STATE_FUNCTIONS.md, No internal form), and binds the hint
// lines of hinted to the edge they precede (core.Edge.Hints, InitHints);
// of a promoted diagram, a post that is a next-state term of promotion has
// the local names it binds rebuilt from its family (ElaborateTerm). An
// omitted post stays omitted: it is the identity (core.Diagram.Identity).
// A post that is not one atom, or that reads a primed or a bound hole, is
// refused, naming its edge; so is a start edge's post reading any hole,
// and a hint the edge breaks (WithHints).
func Elaborate(d *core.Diagram, hinted Hinted) error {
	own := func(state string) []string { return d.OwnVars(state) }
	return elaboratePosts(d.Init, core.First(d.InitDrawn).Line, &d.InitPost, &d.InitHints, d.Edges, own, d.Vars, d.Families, hinted)
}

// Hinted are the hint lines bound to the edges of a diagram
// (csdf.EdgeHints): Init, the start edge's, and Edges, each edge's by its
// index, one per edge, an edge with none having the empty csdf.Hints.
type Hinted struct {
	Init  csdf.Hints
	Edges []csdf.Hints
}

// InPredicates refuses h, the hints of a diagram whose posts are
// predicates, which have no apply to hold them, naming the first line of
// the first edge holding one (docs/NEXT_STATE_FUNCTIONS.md, unchanged and
// copies).
func (h Hinted) InPredicates() error {
	for _, e := range append([]csdf.Hints{h.Init}, h.Edges...) {
		if marker, line := e.First(); line != 0 {
			return csdf.NewParseError(line, 1, fmt.Errorf("the %s line at line %d is a hint of a next-state function, and the diagram's posts are predicates", marker, line))
		}
	}
	return nil
}

// Unhinted are the hints of edges, none bound to any.
func Unhinted(edges []core.Edge) Hinted { return Hinted{Edges: make([]csdf.Hints, len(edges))} }

// elaboratePosts reads the start post, to init at the line initLine, and
// the post of each of edges as Elaborate does, the target's variables
// those own gives, the source's those of vars, binding the hints of
// hinted to the edges and initHints; a post that is one next-state term of
// promotion is read by ElaborateTerm, of the families.
func elaboratePosts(init string, initLine int, initPost *clause.And, initHints *core.Hints, edges []core.Edge, own func(string) []string, vars map[string][]string, families []core.FamilyStates, hinted Hinted) error {
	if len(hinted.Edges) != len(edges) {
		return fmt.Errorf("the hints of %d edges given for %d edges", len(hinted.Edges), len(edges))
	}
	start := Ends{Edge: fmt.Sprintf("line %d: the start edge to %s", initLine, init), Dst: own(init)}
	hints, err := checkPost(*initPost, start, hinted.Init, true)
	if err != nil {
		return err
	}
	*initHints = hints
	for i, e := range edges {
		post := e.Post
		if t, ok := clause.OnePromote(e.Post); ok {
			post, hints, err = ElaborateTerm(families, t, e, hinted.Edges[i])
		} else {
			at := Ends{Edge: fmt.Sprintf("line %d: %s", core.First(e.Drawn).Line, e.Name()), Src: vars[e.Src], Dst: own(e.Dst)}
			hints, err = checkPost(e.Post, at, hinted.Edges[i], false)
		}
		if err != nil {
			return err
		}
		edges[i].Post, edges[i].Hints = post, hints
	}
	return nil
}

// ElaborateTerm is the post of e, the one next-state term t promotion
// wrote (docs/NEXT_STATE_FUNCTIONS.md, Promotion), read back, with the
// hints bound to e: the local names its body binds rebuilt from the family
// of its map among families; a body omitted stays omitted, the identity,
// and a remove is as it is; the hints, naming each field v of the instance
// m.v (docs/NEXT_STATE_FUNCTIONS.md, Hints under promotion), are judged in
// the names of the family and kept as m.v. A term of no family's map is
// refused, naming e, and so is a hint naming no field of the instance.
func ElaborateTerm(families []core.FamilyStates, t clause.Promote, e core.Edge, hints csdf.Hints) (clause.And, core.Hints, error) {
	edge := fmt.Sprintf("line %d: %s", core.First(e.Drawn).Line, e.Name())
	m, ok := t.Map.(clause.Free)
	i := slices.IndexFunc(families, func(f core.FamilyStates) bool { return ok && f.Map == m.Name })
	if i < 0 {
		printed, err := clause.PrintTerm(t.Map)
		if err != nil {
			return clause.And{}, core.Hints{}, fmt.Errorf("%s: a %s of no map of a family: %w", edge, t.Op, err)
		}
		return clause.And{}, core.Hints{}, fmt.Errorf("%s: a %s of %s, which is no map of a family", edge, t.Op, printed)
	}
	f := families[i]
	if t.Op == clause.OpRemove {
		return e.Post, core.Hints{}, nil
	}
	t.Locals = f.Locals(t.Source, t.Target)
	local, err := fieldsOf(f.Map, hints)
	if err != nil {
		return clause.And{}, core.Hints{}, fmt.Errorf("%s: %w", edge, err)
	}
	at := Ends{Edge: edge, Src: f.Vars[t.Source], Dst: f.Vars[t.Target]}
	h, err := checkPost(t.Body, at, local, false)
	if err != nil {
		return clause.And{}, core.Hints{}, err
	}
	return clause.And{Conjuncts: []clause.Formula{t}}, h.Renamed(func(v string) string { return f.Map + "." + v }, core.Same), nil
}

// fieldsOf are hints with each state variable m.v named v, refused when
// one names no field of the instance of the map m.
func fieldsOf(m string, hints csdf.Hints) (csdf.Hints, error) {
	var err error
	field := func(marker string, line int, x csdf.Var) csdf.Var {
		v, ok := strings.CutPrefix(string(x), m+".")
		if !ok && err == nil {
			err = fmt.Errorf("the %s line at line %d names %s, which is no field %s.v of the instance the edge moves", marker, line, x, m)
		}
		return csdf.Var(v)
	}
	out := hints
	out.Unchanged, out.Copies, out.Reads = nil, nil, nil
	for _, x := range hints.Unchanged {
		out.Unchanged = append(out.Unchanged, field(cst.UnchangedMarker, hints.UnchangedLine, x))
	}
	for _, c := range hints.Copies {
		out.Copies = append(out.Copies, csdf.Copy{To: field(cst.CopiesMarker, hints.CopiesLine, c.To), From: field(cst.CopiesMarker, hints.CopiesLine, c.From)})
	}
	for _, r := range hints.Reads {
		out.Reads = append(out.Reads, csdf.Read{Key: string(field(cst.ReadsMarker, hints.ReadsLine, csdf.Var(r.Key))), Holes: r.Holes})
	}
	return out, err
}

// Ends are what an edge's hints are judged against: Edge, naming the
// edge, and the state variables of its source, Src, and of its target,
// Dst.
type Ends struct {
	Edge     string
	Src, Dst []string
}

// checkPost refuses post, the post of the edge at names, unless it is one
// atom reading no primed and no bound hole, and none at all on the start
// edge, and is hints as the edge holds them (WithHints); hints on an
// omitted post are refused.
func checkPost(post clause.And, at Ends, hints csdf.Hints, start bool) (core.Hints, error) {
	edge := at.Edge
	if len(post.Conjuncts) == 0 {
		if !hints.IsEmpty() {
			return core.Hints{}, fmt.Errorf("%s: the hint at line %d is on an edge with no post, which is the identity already", edge, hints.Lines()[0])
		}
		return core.Hints{}, nil
	}
	a, ok := post.Conjuncts[0].(clause.Atom)
	if len(post.Conjuncts) > 1 || !ok {
		return core.Hints{}, fmt.Errorf("%s: a next-state function is one atom of the glue's language, and its post is not: a conjunction or a construct", edge)
	}
	name, bound, err := clause.FirstBoundHole(a)
	if err != nil {
		return core.Hints{}, fmt.Errorf("%s: %w", edge, err)
	}
	if bound {
		return core.Hints{}, fmt.Errorf("%s: a next-state function reads the state before the step and the event, and its post binds ?%s", edge, name)
	}
	for _, t := range a.Args() {
		v, ok := t.(clause.Free)
		if !ok {
			continue
		}
		if start {
			return core.Hints{}, fmt.Errorf("%s: a next-state function of the start reads nothing, there being no state before it, and its post reads %s", edge, clause.FreeName(v))
		}
		if v.Primed {
			return core.Hints{}, fmt.Errorf("%s: a next-state function reads the state before the step, and its post reads %s', a variable after it", edge, v.Name)
		}
	}
	h, err := WithHints(a, at, hints)
	if err != nil {
		return core.Hints{}, fmt.Errorf("%s: %w", edge, err)
	}
	return h, nil
}

// WithHints are hints, bound to the edge at whose post is the atom post,
// as the edge holds them. Refused, naming the line: an unchanged variable
// or a copy target that is not a state variable of both ends of the edge,
// a copy source that is not one of its source, either read by the post as
// no hole; a key of reads that is no state variable of the target, or a
// hole of reads that the post does not read (docs/NEXT_STATE_FUNCTIONS.md,
// unchanged and copies).
func WithHints(post clause.Atom, at Ends, hints csdf.Hints) (core.Hints, error) {
	holes := map[string]bool{}
	for _, t := range post.Args() {
		if v, ok := t.(clause.Free); ok && !v.Primed {
			holes[v.Name] = true
		}
	}
	// stateVar is v, read as a hole, a state variable of the source and,
	// when after, of the target too.
	stateVar := func(line int, marker string, v csdf.Var, after bool) (string, error) {
		name := string(v)
		if !slices.Contains(at.Src, name) {
			if !after {
				return "", fmt.Errorf("the %s line at line %d names %s, which is not a state variable of the source of the edge", marker, line, name)
			}
			return "", fmt.Errorf("the %s line at line %d names %s, which is not a state variable of both the source and the target of the edge", marker, line, name)
		}
		if after && !slices.Contains(at.Dst, name) {
			return "", fmt.Errorf("the %s line at line %d names %s, which is not a state variable of both the source and the target of the edge", marker, line, name)
		}
		if !holes[name] {
			return "", fmt.Errorf("the %s line at line %d names %s, which the post does not read as $%s", marker, line, name, name)
		}
		return name, nil
	}
	var h core.Hints
	for _, v := range hints.Unchanged {
		name, err := stateVar(hints.UnchangedLine, cst.UnchangedMarker, v, true)
		if err != nil {
			return core.Hints{}, err
		}
		h.Unchanged = append(h.Unchanged, name)
	}
	for _, c := range hints.Copies {
		to, err := stateVar(hints.CopiesLine, cst.CopiesMarker, c.To, true)
		if err != nil {
			return core.Hints{}, err
		}
		from, err := stateVar(hints.CopiesLine, cst.CopiesMarker, c.From, false)
		if err != nil {
			return core.Hints{}, err
		}
		h.Copies = append(h.Copies, core.HintCopy{To: to, From: from})
	}
	for _, r := range hints.Reads {
		if !slices.Contains(at.Dst, r.Key) {
			return core.Hints{}, fmt.Errorf("the %s line at line %d names %s, which is not a state variable of the target of the edge", cst.ReadsMarker, hints.ReadsLine, r.Key)
		}
		read := core.HintRead{Key: r.Key}
		for _, x := range r.Holes {
			if !holes[string(x)] {
				return core.Hints{}, fmt.Errorf("the %s line at line %d names $%s, which is no hole of the post", cst.ReadsMarker, hints.ReadsLine, x)
			}
			read.Holes = append(read.Holes, string(x))
		}
		h.Reads = append(h.Reads, read)
	}
	return h, nil
}

// ElaborateController reads each post of the controller of p, a promotion
// in next-state-func mode, as Elaborate does, the target's variables the
// controller's own: the maps are not the controller's to write
// (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
// initLine is the line of the global start edge.
func ElaborateController(p *core.Promotion, initLine int, hinted Hinted) error {
	own := func(state string) []string { return p.Vars[state] }
	return elaboratePosts(p.Init, initLine, &p.InitPost, &p.InitHints, p.Edges, own, p.Vars, nil, hinted)
}
