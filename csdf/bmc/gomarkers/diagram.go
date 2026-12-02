package gomarkers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
)

// Lifted is diagram, as csdfpromote -format json prints it, with every atom
// holding a marker of the Go glue read as the conjuncts the builtins of
// the same constructs give (docs/NO_BUILTIN_SYNTAX.md, Analyses), so that
// the walk and every analysis read the tree they read of the builtins. An
// atom holding no marker stays an opaque atom; a diagram holding no
// marker is given back as it is.
//
// A diagram recording a language other than the Go glue's, or another
// version of its markers, is an error; so is one holding a marker but
// recording no language, a marker whose rendering does not lift back to
// it (Soundness), and a marker of a construct no builtin reads yet.
func Lifted(diagram []byte) ([]byte, error) {
	doc, err := decode(diagram)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Lifted: %w", err)
	}
	if l := doc.Language; l != nil && (l.Name != Language || l.Version != Markers) {
		return nil, fmt.Errorf("gomarkers.Lifted: the diagram records the language %s %s, but the Go glue reads %s, marker version %s",
			l.Name, l.Version, Language, Markers)
	}
	lift := &diagramLifter{recorded: doc.Language != nil, avoid: freeNames(doc)}
	changed, err := eachClause(&doc, lift.clause)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Lifted: %w", err)
	}
	if !changed {
		return diagram, nil
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Lifted: %w", err)
	}
	return out, nil
}

// Marked is diagram, as csdfpromote -format json prints it, with every
// builtin and ∃ of its clauses spelled as a marker atom of the Go glue,
// recording the Go glue's language: what Lifted reads back as diagram.
func Marked(diagram []byte) ([]byte, error) {
	doc, err := decode(diagram)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Marked: %w", err)
	}
	mark := &marker{avoid: freeNames(doc)}
	if _, err := eachClause(&doc, mark.clause); err != nil {
		return nil, fmt.Errorf("gomarkers.Marked: %w", err)
	}
	doc.Language = &core.Language{Name: Language, Version: Markers}
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Marked: %w", err)
	}
	return out, nil
}

func decode(diagram []byte) (core.DiagramDoc, error) {
	d := json.NewDecoder(bytes.NewReader(diagram))
	d.DisallowUnknownFields()
	var doc core.DiagramDoc
	if err := d.Decode(&doc); err != nil {
		return core.DiagramDoc{}, err
	}
	return doc, nil
}

// eachClause replaces each clause of doc by what rewrite makes of it,
// re-encoding only the clauses rewrite says it changed; changed says
// whether any is.
func eachClause(doc *core.DiagramDoc, rewrite func(clause.And) (clause.And, bool, error)) (bool, error) {
	changedAny := false
	one := func(docs *[]core.FormulaDoc, where string) error {
		f, err := core.FormulaOfDocs(*docs)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		g, changed, err := rewrite(f)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		if !changed {
			return nil
		}
		out, err := core.FormulaDocOf(g)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		*docs, changedAny = out, true
		return nil
	}
	if err := one(&doc.InitPost, "the start edge"); err != nil {
		return false, err
	}
	for i := range doc.Edges {
		e := &doc.Edges[i]
		where := fmt.Sprintf("%s --> %s : %s (line %d)", e.Src, e.Dst, e.Label, e.Line)
		if err := one(&e.Guard, where); err != nil {
			return false, err
		}
		if err := one(&e.Post, where); err != nil {
			return false, err
		}
	}
	for i := range doc.Ends {
		if err := one(&doc.Ends[i].Guard, "the end edge from "+doc.Ends[i].Src); err != nil {
			return false, err
		}
	}
	return changedAny, nil
}

// freeNames are the names of the variables the clauses of doc read, which
// a variable bound while lifting or marking avoids.
func freeNames(doc core.DiagramDoc) map[string]bool {
	avoid := map[string]bool{}
	add := func(docs []core.FormulaDoc) {
		f, err := core.FormulaOfDocs(docs)
		if err != nil {
			return // eachClause reports it
		}
		for _, v := range clause.FreeVars(f) {
			avoid[v.Name] = true
		}
	}
	add(doc.InitPost)
	for _, e := range doc.Edges {
		add(e.Guard)
		add(e.Post)
	}
	for _, e := range doc.Ends {
		add(e.Guard)
	}
	return avoid
}

// fresh is a name avoid does not hold, then held by it.
func fresh(avoid map[string]bool) clause.Free {
	name := clause.Fresh(avoid, "csdf_bound")
	avoid[name] = true
	return clause.Free{Name: name}
}

// -- lift ---------------------------------------------------------------------

type diagramLifter struct {
	recorded bool
	avoid    map[string]bool
}

func (l *diagramLifter) clause(f clause.And) (clause.And, bool, error) {
	out := clause.And{}
	changed := false
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case clause.Atom:
			cs, lifted, err := l.atom(c)
			if err != nil {
				return clause.And{}, false, err
			}
			out.Conjuncts = append(out.Conjuncts, cs...)
			changed = changed || lifted
		case clause.Exists:
			v := fresh(l.avoid)
			body, err := clause.Open(c, v)
			if err != nil {
				return clause.And{}, false, err
			}
			lifted, ch, err := l.clause(body)
			if err != nil {
				return clause.And{}, false, err
			}
			if !ch {
				out.Conjuncts = append(out.Conjuncts, c)
				continue
			}
			e, err := clause.Close(lifted, v, c.Type)
			if err != nil {
				return clause.And{}, false, err
			}
			out.Conjuncts = append(out.Conjuncts, e)
			changed = true
		default:
			out.Conjuncts = append(out.Conjuncts, c)
		}
	}
	return out, changed, nil
}

// atom is the conjuncts the atom a is: those its marker spells, lifted
// true, or a itself.
func (l *diagramLifter) atom(a clause.Atom) ([]clause.Formula, bool, error) {
	w, terms, err := clause.Wire(a)
	if err != nil {
		return nil, false, err
	}
	source := Source(w.Text, w.Holes)
	form, ok := Lift(source, w.Primed)
	if !ok {
		return []clause.Formula{a}, false, nil
	}
	shown := strconv.Quote(source)
	if !l.recorded {
		return nil, false, fmt.Errorf("the atom %s holds a marker, but the diagram records no language; record ' CSDF-LANGUAGE %s %s", shown, Language, Markers)
	}
	back, err := Render(form)
	if err != nil {
		return nil, false, fmt.Errorf("the atom %s: the Go glue cannot render what it lifts: %w", shown, err)
	}
	if again, ok := Lift(back, w.Primed); !ok || !Equal(again, form) {
		return nil, false, fmt.Errorf("the Go glue lifts the atom %s as %v, but lifts its own rendering of that, %s, otherwise: the glue is wrong", shown, form, back)
	}
	cs, err := (&conjuncts{terms: terms, shown: shown, avoid: l.avoid}).of(form)
	if err != nil {
		return nil, false, err
	}
	return cs, true, nil
}

// conjuncts are the conjuncts of a form lifted of the atom shown, whose
// arguments are terms.
type conjuncts struct {
	terms []clause.Term
	shown string
	avoid map[string]bool
}

// builtinOps are the constructs a builtin of the same name gives, by their
// arguments.
var builtinOps = []string{"eq", "ne", "in", "notin", "update", "frame", "empty"}

func (c *conjuncts) of(form any) ([]clause.Formula, error) {
	name, args, err := onlyKey(form)
	if err != nil {
		return nil, err
	}
	switch {
	case name == "and":
		fs, err := list(args)
		if err != nil {
			return nil, err
		}
		var out []clause.Formula
		for _, f := range fs {
			cs, err := c.of(f)
			if err != nil {
				return nil, err
			}
			out = append(out, cs...)
		}
		return out, nil
	case name == "atom":
		a, err := c.atom(args)
		if err != nil {
			return nil, err
		}
		return []clause.Formula{a}, nil
	case slices.Contains(builtinOps, name):
		ts, err := list(args)
		if err != nil {
			return nil, err
		}
		b := clause.Builtin{Op: clause.Op(name)}
		for _, t := range ts {
			term, err := c.term(t)
			if err != nil {
				return nil, err
			}
			b.Args = append(b.Args, term)
		}
		return []clause.Formula{b}, nil
	case name == "at":
		as, err := list(args)
		if err != nil {
			return nil, err
		}
		r, err := c.term(as[0])
		if err != nil {
			return nil, err
		}
		b := clause.Builtin{Op: clause.OpAt, Args: []clause.Term{r}}
		for _, s := range as[1:] {
			b.States = append(b.States, s.(string))
		}
		return []clause.Formula{b}, nil
	case name == "inputs":
		obj := args.(map[string]any)
		ins, err := c.args(obj["in"])
		if err != nil {
			return nil, err
		}
		fields, err := c.args(obj["fields"])
		if err != nil {
			return nil, err
		}
		return []clause.Formula{clause.Builtin{Op: clause.OpInputs, Function: obj["function"].(string), Inputs: len(ins), Args: append(ins, fields...)}}, nil
	case name == "exists":
		obj := args.(map[string]any)
		i, err := Index(obj["bound"])
		if err != nil {
			return nil, err
		}
		bound, ok := c.terms[i].(clause.Free)
		if !ok || bound.Primed {
			return nil, fmt.Errorf("the atom %s binds %v, which is no name", c.shown, c.terms[i])
		}
		body, err := c.of(obj["body"])
		if err != nil {
			return nil, err
		}
		e, err := clause.Close(clause.And{Conjuncts: body}, bound, obj["type"].(string))
		if err != nil {
			return nil, fmt.Errorf("the atom %s: %w", c.shown, err)
		}
		return []clause.Formula{e}, nil
	}
	return nil, fmt.Errorf("the atom %s spells the construct %s, but the Go glue's walk does not read the construct %s yet", c.shown, name, name)
}

func (c *conjuncts) args(x any) ([]clause.Term, error) {
	is, err := list(x)
	if err != nil {
		return nil, err
	}
	out := make([]clause.Term, len(is))
	for j, i := range is {
		n, err := Index(i)
		if err != nil {
			return nil, err
		}
		out[j] = c.terms[n]
	}
	return out, nil
}

func (c *conjuncts) term(t any) (clause.Term, error) {
	kind, v, err := onlyKey(t)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "arg":
		n, err := Index(v)
		if err != nil {
			return nil, err
		}
		return c.terms[n], nil
	case "value":
		data, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		lit, err := clause.ParseLiteral(string(data))
		if err != nil {
			return nil, fmt.Errorf("the atom %s: %w", c.shown, err)
		}
		return lit, nil
	}
	return nil, fmt.Errorf("the atom %s holds a term of the glue's language, %v: the Go glue's walk does not read a term of the glue's language in a construct", c.shown, v)
}

// atom is the atom a, an atom over the lifted atom's arguments, over those
// it reads alone.
func (c *conjuncts) atom(a any) (clause.Atom, error) {
	obj := a.(map[string]any)
	text, err := texts(obj["text"])
	if err != nil {
		return clause.Atom{}, err
	}
	hs, err := list(obj["holes"])
	if err != nil {
		return clause.Atom{}, err
	}
	var used []int
	holes := make([]int, len(hs))
	for i, h := range hs {
		n, err := Index(h)
		if err != nil {
			return clause.Atom{}, err
		}
		if !slices.Contains(used, n) {
			used = append(used, n)
		}
		holes[i] = slices.Index(used, n)
	}
	args := make([]clause.Term, len(used))
	for i, n := range used {
		args[i] = c.terms[n]
	}
	return clause.AtomOf(text, holes, args)
}

// -- mark ---------------------------------------------------------------------

type marker struct{ avoid map[string]bool }

func (m *marker) clause(f clause.And) (clause.And, bool, error) {
	out := clause.And{}
	changed := false
	for _, c := range f.Conjuncts {
		if a, ok := c.(clause.Atom); ok {
			out.Conjuncts = append(out.Conjuncts, a)
			continue
		}
		var terms []clause.Term
		form, err := m.form(c, &terms)
		if err != nil {
			return clause.And{}, false, err
		}
		source, err := Render(form)
		if err != nil {
			return clause.And{}, false, err
		}
		a, err := atomOfSource(source, terms)
		if err != nil {
			return clause.And{}, false, err
		}
		out.Conjuncts = append(out.Conjuncts, a)
		changed = true
	}
	return out, changed, nil
}

// atomOfSource is the atom of source, its hole _N reading terms[N].
func atomOfSource(source string, terms []clause.Term) (clause.Atom, error) {
	text, holes := Split(source)
	var order []int
	renumbered := make([]int, len(holes))
	for i, h := range holes {
		if !slices.Contains(order, h) {
			order = append(order, h)
		}
		renumbered[i] = slices.Index(order, h)
	}
	args := make([]clause.Term, len(order))
	for i, h := range order {
		args[i] = terms[h]
	}
	return clause.AtomOf(text, renumbered, args)
}

// form is the form of the conjunct c, its terms the arguments terms
// gathers.
func (m *marker) form(c clause.Formula, terms *[]clause.Term) (Form, error) {
	switch c := c.(type) {
	case clause.Atom:
		w, ts, err := clause.Wire(c)
		if err != nil {
			return nil, err
		}
		holes := make([]int, len(w.Holes))
		for i, h := range w.Holes {
			holes[i] = indexOf(terms, ts[h])
		}
		return Form{"atom": map[string]any{"text": w.Text, "holes": holes, "primed": []bool{}}}, nil
	case clause.Exists:
		v := fresh(m.avoid)
		body, err := clause.Open(c, v)
		if err != nil {
			return nil, err
		}
		var forms []any
		for _, b := range body.Conjuncts {
			f, err := m.form(b, terms)
			if err != nil {
				return nil, err
			}
			forms = append(forms, f)
		}
		var f any = Form{"and": forms}
		if len(forms) == 1 {
			f = forms[0]
		}
		return Form{"exists": map[string]any{"type": c.Type, "bound": indexOf(terms, v), "body": f}}, nil
	case clause.Builtin:
		if c.Op == clause.OpInputs {
			idx := make([]int, len(c.Args))
			for i, t := range c.Args {
				idx[i] = indexOf(terms, t)
			}
			return Form{"inputs": map[string]any{"function": c.Function, "in": idx[:c.Inputs], "fields": idx[c.Inputs:]}}, nil
		}
		args := []any{}
		for _, t := range c.Args {
			if lit, ok := t.(clause.Lit); ok {
				d := json.NewDecoder(bytes.NewReader([]byte(lit.Text)))
				d.UseNumber()
				var v any
				if err := d.Decode(&v); err != nil {
					return nil, err
				}
				args = append(args, map[string]any{"value": v})
				continue
			}
			args = append(args, map[string]any{"arg": indexOf(terms, t)})
		}
		for _, s := range c.States {
			args = append(args, s)
		}
		return Form{string(c.Op): args}, nil
	}
	return nil, fmt.Errorf("no conjunct %#v", c)
}

func indexOf(terms *[]clause.Term, t clause.Term) int {
	for i, u := range *terms {
		if reflect.DeepEqual(u, t) {
			return i
		}
	}
	*terms = append(*terms, t)
	return len(*terms) - 1
}
