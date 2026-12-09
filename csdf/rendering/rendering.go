// Package rendering reads and writes the constructs of a diagram's clauses
// through a glue's rendering (docs/NO_BUILTIN_SYNTAX.md): Lift reads an
// atom holding a marker as the conjuncts the builtins of the same
// constructs give, and Mark spells every builtin and ∃ as a marker atom.
// The glue is any that renders and lifts FORMs: the Go glue's static table
// in-process, or a glue of the evaluator protocol.
package rendering

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// indexFields, fieldFields and letFields are the keys of the FORMs of
// index, field and let, map and key, of and name, and body and bindings, as
// the table of the constructs gives them.
var indexFields, fieldFields, letFields, anyValueFields = constructFields("index"), constructFields("field"), constructFields("let"), constructFields("any_value")

func constructFields(name string) [2]string {
	fields, ok := constructs.Fields(name)
	if !ok || len(fields) != 2 {
		panic(fmt.Sprintf("rendering: the table of the constructs has no %s of two fields", name))
	}
	return [2]string{fields[0], fields[1]}
}

// Form is a FORM of render and lift, its literals plain JSON values.
type Form = map[string]any

// Glue is the rendering of a glue: the language and marker version it
// renders, Render spelling a FORM as an atom whose arguments are primed as
// primed says, and Lift reading an atom as the FORM its markers spell in
// the marker version version, one the glue reads, ok false when it holds
// none. Every tool lifts the version the glue renders but the rewrite mode
// of csdflint, which lifts the version a diagram records
// (docs/NO_BUILTIN_SYNTAX.md, Migration and versioning).
type Glue interface {
	Language() core.Language
	Render(form Form, role core.Role, primed []bool) (clause.AtomWire, error)
	Lift(atom clause.AtomWire, role core.Role, version string) (form Form, ok bool, err error)
}

// Equal says whether the forms a and b are the same JSON; a form that is
// no JSON is an error.
func Equal(a, b any) (bool, error) {
	na, err := normal(a)
	if err != nil {
		return false, fmt.Errorf("rendering.Equal: %w", err)
	}
	nb, err := normal(b)
	if err != nil {
		return false, fmt.Errorf("rendering.Equal: %w", err)
	}
	return reflect.DeepEqual(na, nb), nil
}

func normal(x any) (any, error) {
	data, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var out any
	if err := d.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// Index is the index of an argument i, a FORM's INDEX.
func Index(i any) (int, error) {
	var n int
	switch i := i.(type) {
	case int:
		n = i
	case float64:
		if i != float64(int(i)) {
			return 0, fmt.Errorf("%v is not the index of an argument", i)
		}
		n = int(i)
	case json.Number:
		m, err := strconv.Atoi(string(i))
		if err != nil {
			return 0, fmt.Errorf("%v is not the index of an argument", i)
		}
		n = m
	default:
		return 0, fmt.Errorf("%v is not the index of an argument", i)
	}
	if n < 0 {
		return 0, fmt.Errorf("%d is not the index of an argument", n)
	}
	return n, nil
}

// Lifted is diagram, as csdfpromote -format json prints it, with every atom
// holding a marker read through g as the conjuncts the builtins of the same
// constructs give (docs/NO_BUILTIN_SYNTAX.md, Analyses). An atom holding no
// marker stays an opaque atom; a diagram holding no marker is given back as
// it is.
//
// A diagram recording a language other than g's is an error; so is one
// holding a marker but recording no language, a marker whose rendering
// does not lift back to it (Soundness), and a marker of a construct no
// builtin reads yet.
func Lifted(diagram []byte, g Glue) ([]byte, error) {
	doc, err := core.ReadDiagramDoc(diagram)
	if err != nil {
		return nil, fmt.Errorf("rendering.Lifted: %w", err)
	}
	changed, err := liftDoc(&doc, g)
	if err != nil {
		return nil, fmt.Errorf("rendering.Lifted: %w", err)
	}
	if !changed {
		return diagram, nil
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("rendering.Lifted: %w", err)
	}
	return out, nil
}

// LiftDiagram is Lifted of d: d with every atom holding a marker read
// through g as the conjuncts the builtins of the same constructs give, and
// an error where Lifted gives one.
func LiftDiagram(d *core.Diagram, g Glue) (*core.Diagram, error) {
	doc, err := core.DiagramDocOf(d)
	if err != nil {
		return nil, fmt.Errorf("rendering.LiftDiagram: %w", err)
	}
	if _, err := liftDoc(&doc, g); err != nil {
		return nil, fmt.Errorf("rendering.LiftDiagram: %w", err)
	}
	lifted, err := doc.Diagram()
	if err != nil {
		return nil, fmt.Errorf("rendering.LiftDiagram: %w", err)
	}
	return lifted, nil
}

// liftDoc reads every clause of doc through g in place, saying whether any
// changed.
func liftDoc(doc *core.DiagramDoc, g Glue) (bool, error) {
	if err := Recorded(doc.Language, g); err != nil {
		return false, err
	}
	return core.RewriteClauses(doc, func(f clause.And, role core.Role) (clause.And, bool, error) {
		return liftClause(g, f, role, doc.Language)
	})
}

// Recorded refuses a language l recorded by a diagram that is not g's,
// its name by core.ResolveLanguage, or whose marker version is not the one
// g renders; nil, recording none, is read with any glue.
func Recorded(l *core.Language, g Glue) error {
	want := g.Language()
	if _, err := core.ResolveLanguage(l, want.Name); err != nil {
		return err
	}
	if l != nil && l.Version != want.Version {
		return fmt.Errorf("the diagram records the %s marker version %s, but the glue given renders %s", l.Name, l.Version, want.Version)
	}
	return nil
}

// freeNames are the names of the variables f reads and every word of the
// text of its atoms, which a variable bound while lifting or marking f
// avoids: a bound hole ?name written so is no ?name of the text
// (docs/NO_BUILTIN_SYNTAX.md, Binders).
func freeNames(f clause.And) map[string]bool {
	avoid := map[string]bool{}
	for _, v := range clause.FreeVars(f) {
		avoid[v.Name] = true
	}
	textWords(f, avoid)
	return avoid
}

// textWords gathers into words every run of identifier characters of the
// text of the atoms of f.
func textWords(f clause.And, words map[string]bool) {
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case clause.Atom:
			for _, p := range c.Parts {
				if t, ok := p.(clause.Text); ok {
					for _, w := range strings.FieldsFunc(string(t), func(r rune) bool { return !ident.IsRune(r) }) {
						words[w] = true
					}
				}
			}
		case clause.Exists:
			textWords(c.Body, words)
		}
	}
}

// liftClause is f, a clause of role in a diagram recording the language
// recorded, read through g: every atom holding a marker as the constructs
// it spells and every conjunction as its conjuncts; a diagram recording no
// language holds no marker and is read as written. changed says whether
// any atom was read so. The one reading of
// markers: Lifted, LiftWith and the composing tools read through it.
func liftClause(g Glue, f clause.And, role core.Role, recorded *core.Language) (clause.And, bool, error) {
	if err := Recorded(recorded, g); err != nil {
		return clause.And{}, false, err
	}
	return newLifter(g, g.Language().Version, f, recorded).clause(f, role)
}

// liftRewritten is liftClause of a clause csdflint -rewrite reads, its
// markers of version, the one a diagram recording recorded records; a
// diagram recording a language other than g's is an error, whatever
// version it records.
func liftRewritten(g Glue, version string, f clause.And, role core.Role, recorded *core.Language) (clause.And, bool, error) {
	if _, err := core.ResolveLanguage(recorded, g.Language().Name); err != nil {
		return clause.And{}, false, err
	}
	return newLifter(g, version, f, recorded).clause(f, role)
}

func newLifter(g Glue, version string, f clause.And, recorded *core.Language) *lifter {
	return &lifter{glue: g, version: version, recorded: recorded != nil, avoid: freeNames(f)}
}

// fresh is a name avoid does not hold, then held by it: hint, the name an
// ∃ is printed with, made fresh, or csdf_bound for no hint.
func fresh(avoid map[string]bool, hint string) clause.Free {
	if hint == "" {
		hint = "csdf_bound"
	}
	name := clause.Fresh(avoid, hint)
	avoid[name] = true
	return clause.Free{Name: name}
}

// -- lift ---------------------------------------------------------------------

type lifter struct {
	glue Glue
	// version is the marker version lifted; a lifted marker's rendering
	// is read back in the version the glue renders.
	version  string
	recorded bool
	avoid    map[string]bool
}

func (l *lifter) clause(f clause.And, role core.Role) (clause.And, bool, error) {
	out := clause.And{}
	changed := false
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case clause.Atom:
			cs, lifted, err := l.atom(c, role)
			if err != nil {
				return clause.And{}, false, err
			}
			out.Conjuncts = append(out.Conjuncts, cs...)
			changed = changed || lifted
		case clause.Exists:
			v := fresh(l.avoid, c.Hint)
			body, err := clause.Open(c, v)
			if err != nil {
				return clause.And{}, false, err
			}
			lifted, ch, err := l.clause(body, role)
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
func (l *lifter) atom(a clause.Atom, role core.Role) ([]clause.Formula, bool, error) {
	w, terms, err := clause.Wire(a)
	if err != nil {
		return nil, false, err
	}
	w, terms, form, ok, err := l.lift(w, terms, role)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return []clause.Formula{a}, false, nil
	}
	shown := strconv.Quote(shownAtom(w))
	lang := l.glue.Language()
	if !l.recorded {
		if holdsConstruct(form) {
			return nil, false, fmt.Errorf("the atom %s holds a marker, but the diagram records no language; record ' CSDF-LANGUAGE %s %s", shown, lang.Name, lang.Version)
		}
		// A diagram recording no language is read as written
		// (docs/NO_BUILTIN_SYNTAX.md, Implementation order, item 15).
		return []clause.Formula{a}, false, nil
	}
	back, err := l.glue.Render(form, role, w.Primed)
	if err != nil {
		return nil, false, fmt.Errorf("the atom %s: the %s glue cannot render what it lifts: %w", shown, lang.Name, err)
	}
	back.Primed = w.Primed
	back.Bound = w.Bound
	again, ok, err := l.glue.Lift(back, role, lang.Version)
	if err != nil {
		return nil, false, fmt.Errorf("the atom %s: the %s glue cannot lift its own rendering %q: %w", shown, lang.Name, shownAtom(back), err)
	}
	same, err := Equal(again, form)
	if err != nil {
		return nil, false, fmt.Errorf("the atom %s: %w", shown, err)
	}
	if !ok || !same {
		return nil, false, fmt.Errorf("the %s glue lifts the atom %s as %v, but lifts its own rendering of that, %q, otherwise: the glue is wrong", lang.Name, shown, form, shownAtom(back))
	}
	cs, err := (&conjuncts{terms: terms, shown: shown, version: l.version}).of(form)
	if err != nil {
		return nil, false, err
	}
	uncut, err := clause.UncutBoundHoles(clause.And{Conjuncts: cs})
	if err != nil {
		return nil, false, fmt.Errorf("the atom %s: %w", shown, err)
	}
	return uncut.Conjuncts, true, nil
}

// dollarBinders is the marker version every glue spelled the bound name of
// an exists in as a hole $name, which only csdflint -rewrite lifts.
const dollarBinders = "1"

// lift is the form the glue lifts of the atom w over terms, with its
// candidate bound holes cut (docs/NO_BUILTIN_SYNTAX.md, Holes): those of
// the names an exists binds, cut again alone, so that every other ?name
// reaches the glue as the text it is; the atom w is that lifted. Marker
// version 1 has no bound holes: its atoms are lifted as they are.
func (l *lifter) lift(w clause.AtomWire, terms []clause.Term, role core.Role) (clause.AtomWire, []clause.Term, Form, bool, error) {
	cw, cterms := clause.CutBoundHoles(w, terms, clause.EveryName)
	if len(cterms) == len(terms) || l.version == dollarBinders {
		form, ok, err := l.glue.Lift(w, role, l.version)
		return w, terms, form, ok, err
	}
	form, ok, err := l.glue.Lift(cw, role, l.version)
	if err != nil || !ok {
		return w, terms, form, ok, err
	}
	bound := map[string]bool{}
	boundNames(form, cterms, bound)
	cw, cterms = clause.CutBoundHoles(w, terms, func(name string) bool { return bound[name] })
	form, ok, err = l.glue.Lift(cw, role, l.version)
	if err != nil || !ok {
		return cw, cterms, form, ok, err
	}
	again := map[string]bool{}
	boundNames(form, cterms, again)
	if !maps.Equal(bound, again) {
		return clause.AtomWire{}, nil, nil, false, fmt.Errorf("the %s glue binds %v in the atom %s, but %v once only those are cut: the glue is wrong",
			l.glue.Language().Name, slices.Sorted(maps.Keys(bound)), shownAtom(w), slices.Sorted(maps.Keys(again)))
	}
	return cw, cterms, form, true, nil
}

// boundNames gathers into names the names of the candidate bound holes
// among terms that an exists of form binds.
func boundNames(form any, terms []clause.Term, names map[string]bool) {
	switch x := form.(type) {
	case map[string]any:
		if e, ok := x["exists"].(map[string]any); ok && len(x) == 1 {
			if i, err := Index(e["bound"]); err == nil && i < len(terms) {
				if name, ok := clause.BoundHoleName(terms[i]); ok {
					names[name] = true
				}
			}
		}
		for _, v := range x {
			boundNames(v, terms, names)
		}
	case []any:
		for _, v := range x {
			boundNames(v, terms, names)
		}
	}
}

// holdsConstruct says whether form holds a construct other than and: a
// marker.
func holdsConstruct(form any) bool {
	name, args, err := onlyKey(form)
	if err != nil || name == "atom" {
		return false
	}
	if name != "and" {
		return true
	}
	fs, err := list(args)
	if err != nil {
		return true
	}
	return slices.ContainsFunc(fs, holdsConstruct)
}

// shownAtom is the atom w as a message shows it, each hole $N by the
// argument N it reads.
func shownAtom(w clause.AtomWire) string {
	s := w.Text[0]
	for i, h := range w.Holes {
		s += "$" + strconv.Itoa(h) + w.Text[i+1]
	}
	return s
}

// conjuncts are the conjuncts of a form lifted of the atom shown, whose
// arguments are terms.
type conjuncts struct {
	terms []clause.Term
	shown string
	// version is the marker version lifted.
	version string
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
		if len(as) < 2 {
			return nil, fmt.Errorf("the atom %s spells at with %d arguments, not a term and a state or more", c.shown, len(as))
		}
		r, err := c.term(as[0])
		if err != nil {
			return nil, err
		}
		b := clause.Builtin{Op: clause.OpAt, Args: []clause.Term{r}}
		for _, s := range as[1:] {
			name, ok := s.(string)
			if !ok {
				return nil, fmt.Errorf("the atom %s spells at with the state %v, not a name", c.shown, s)
			}
			b.States = append(b.States, name)
		}
		return []clause.Formula{b}, nil
	case name == "inputs":
		obj, ok := args.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("the atom %s spells inputs with %v, not an object", c.shown, args)
		}
		ins, err := c.args(obj["in"])
		if err != nil {
			return nil, err
		}
		fields, err := c.args(obj["fields"])
		if err != nil {
			return nil, err
		}
		function, ok := obj["function"].(string)
		if !ok {
			return nil, fmt.Errorf("the atom %s spells inputs of the function %v, not a name", c.shown, obj["function"])
		}
		return []clause.Formula{clause.Builtin{Op: clause.OpInputs, Function: function, Inputs: len(ins), Args: append(ins, fields...)}}, nil
	case name == "exists":
		obj, ok := args.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("the atom %s spells exists with %v, not an object", c.shown, args)
		}
		i, err := c.index(obj["bound"])
		if err != nil {
			return nil, err
		}
		name, ok := clause.BoundHoleName(c.terms[i])
		v := clause.BoundHole(name)
		if old, isFree := c.terms[i].(clause.Free); c.version == dollarBinders && isFree && !old.Primed {
			name, v, ok = old.Name, old, true
		}
		if !ok {
			return nil, fmt.Errorf("the atom %s binds %v, which is no bound hole ?name", c.shown, c.terms[i])
		}
		typ, ok := obj["type"].(string)
		if !ok {
			return nil, fmt.Errorf("the atom %s binds over the type %v, not a name", c.shown, obj["type"])
		}
		body, err := c.of(obj["body"])
		if err != nil {
			return nil, err
		}
		e, err := clause.Close(clause.And{Conjuncts: body}, v, typ)
		if err != nil {
			return nil, fmt.Errorf("the atom %s: %w", c.shown, err)
		}
		e.Hint = name
		return []clause.Formula{e}, nil
	case name == "let":
		return c.let(args)
	case name == "any_value":
		return c.anyValue(args)
	case slices.Contains(promoteOps, clause.PromoteOp(name)):
		return c.promote(clause.PromoteOp(name), args)
	}
	return nil, fmt.Errorf("the atom %s spells the construct %s, but the tools' tree does not read the construct %s yet", c.shown, name, name)
}

// promoteOps are the next-state terms of promotion, each spelled with the
// fields the table of the constructs names.
var promoteOps = []clause.PromoteOp{clause.OpPromote, clause.OpCreate, clause.OpRemove}

// promote is the next-state term op of the fields args: its body the
// conjuncts its form gives, which the reader of a promotion rebuilds into
// the apply they are (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
func (c *conjuncts) promote(op clause.PromoteOp, args any) ([]clause.Formula, error) {
	obj, ok := args.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the atom %s spells %s with %v, not an object", c.shown, op, args)
	}
	p := clause.Promote{Op: op}
	var err error
	if p.Map, err = c.term(obj["map"]); err != nil {
		return nil, err
	}
	if p.Key, err = c.term(obj["key"]); err != nil {
		return nil, err
	}
	for field, state := range map[string]*string{"source": &p.Source, "target": &p.Target} {
		if v, given := obj[field]; given {
			if *state, ok = v.(string); !ok {
				return nil, fmt.Errorf("the atom %s spells %s with the %s %v, not a state", c.shown, op, field, v)
			}
		}
	}
	if body, given := obj["body"]; given {
		cs, err := c.of(body)
		if err != nil {
			return nil, err
		}
		p.Body = clause.And{Conjuncts: cs}
	}
	return []clause.Formula{p}, nil
}

// anyValue is the any_value args: the variable after the step its hole names ranging
// over its type.
func (c *conjuncts) anyValue(args any) ([]clause.Formula, error) {
	obj, ok := args.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the atom %s spells any_value with %v, not an object", c.shown, args)
	}
	i, err := c.index(obj[anyValueFields[0]])
	if err != nil {
		return nil, err
	}
	if v, ok := c.terms[i].(clause.Free); !ok || !v.Primed {
		return nil, fmt.Errorf("the atom %s spells any_value of %v, not a variable after the step", c.shown, c.terms[i])
	}
	typ, ok := obj[anyValueFields[1]].(string)
	if !ok {
		return nil, fmt.Errorf("the atom %s spells any_value over the type %v, not a name", c.shown, obj[anyValueFields[1]])
	}
	return []clause.Formula{clause.AnyValue{Var: c.terms[i], Type: typ}}, nil
}

// let is the body of the let args with each of its bound holes replaced by
// its TERM at once, a hole of an atom replaced hinted by the bound hole's
// name (docs/NO_BUILTIN_SYNTAX.md, Constructs).
func (c *conjuncts) let(args any) ([]clause.Formula, error) {
	obj, ok := args.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the atom %s spells let with %v, not an object", c.shown, args)
	}
	bs, ok := obj[letFields[1]].([]any)
	if !ok {
		return nil, fmt.Errorf("the atom %s binds %v, not a list of bindings", c.shown, obj[letFields[1]])
	}
	bound := map[clause.Free]clause.Term{}
	for _, b := range bs {
		binding, ok := b.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("the atom %s binds %v, not a hole and a term", c.shown, b)
		}
		i, err := c.index(binding["hole"])
		if err != nil {
			return nil, err
		}
		v, ok := c.terms[i].(clause.Free)
		if !ok {
			return nil, fmt.Errorf("the atom %s binds %v, which is no hole", c.shown, c.terms[i])
		}
		if _, twice := bound[v]; twice {
			return nil, fmt.Errorf("the atom %s binds the hole %s twice", c.shown, v.Name)
		}
		t, err := c.term(binding["term"])
		if err != nil {
			return nil, err
		}
		bound[v] = t
	}
	body, err := c.of(obj[letFields[0]])
	if err != nil {
		return nil, err
	}
	out := make([]clause.Formula, len(body))
	for i, f := range body {
		out[i] = letIn(f, bound)
	}
	return out, nil
}

// letIn is f with each free variable bound replaces replaced by its term
// at once (clause.SubstituteAll), a hole of an atom that is one hinted by
// its name.
func letIn(f clause.Formula, bound map[clause.Free]clause.Term) clause.Formula {
	return clause.SubstituteAll(hinted(f, bound), bound)
}

// hinted is f with each hole of an atom that is a variable of bound hinted
// by the variable's name.
func hinted(f clause.Formula, bound map[clause.Free]clause.Term) clause.Formula {
	switch f := f.(type) {
	case clause.Atom:
		parts := make([]clause.Part, len(f.Parts))
		for i, p := range f.Parts {
			parts[i] = p
			if h, ok := p.(clause.Hole); ok {
				if v, ok := h.Term.(clause.Free); ok {
					if _, isBound := bound[v]; isBound {
						parts[i] = clause.Hole{Term: h.Term, Hint: v.Name}
					}
				}
			}
		}
		return clause.Atom{Parts: parts}
	case clause.Exists:
		body := make([]clause.Formula, len(f.Body.Conjuncts))
		for i, b := range f.Body.Conjuncts {
			body[i] = hinted(b, bound)
		}
		return clause.Exists{Hint: f.Hint, Type: f.Type, Body: clause.And{Conjuncts: body}}
	}
	return f
}

// index is the argument i of the lifted atom, refused beyond its
// arguments.
func (c *conjuncts) index(i any) (int, error) {
	n, err := Index(i)
	if err != nil {
		return 0, fmt.Errorf("the atom %s: %w", c.shown, err)
	}
	if n >= len(c.terms) {
		return 0, fmt.Errorf("the atom %s: the form reads the argument %d of %d", c.shown, n, len(c.terms))
	}
	return n, nil
}

func (c *conjuncts) args(x any) ([]clause.Term, error) {
	is, err := list(x)
	if err != nil {
		return nil, err
	}
	out := make([]clause.Term, len(is))
	for j, i := range is {
		n, err := c.index(i)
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
		n, err := c.index(v)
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
	case "index":
		obj, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("the atom %s lifts an index %v, not an object", c.shown, v)
		}
		m, err := c.term(obj[indexFields[0]])
		if err != nil {
			return nil, err
		}
		k, err := c.term(obj[indexFields[1]])
		if err != nil {
			return nil, err
		}
		return clause.Index{Map: m, Key: k}, nil
	case "field":
		obj, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("the atom %s lifts a field %v, not an object", c.shown, v)
		}
		of, err := c.term(obj[fieldFields[0]])
		if err != nil {
			return nil, err
		}
		name, ok := obj[fieldFields[1]].(string)
		if !ok {
			return nil, fmt.Errorf("the atom %s lifts a field named %v, not by a name", c.shown, obj[fieldFields[1]])
		}
		return clause.Field{Of: of, Name: name}, nil
	}
	return nil, fmt.Errorf("the atom %s holds a term of the glue's language, %v: the tools do not read a term of the glue's language in a construct", c.shown, v)
}

// atom is the atom a, an atom over the lifted atom's arguments, over those
// it reads alone.
func (c *conjuncts) atom(a any) (clause.Atom, error) {
	obj, ok := a.(map[string]any)
	if !ok {
		return clause.Atom{}, fmt.Errorf("the atom %s lifts an atom %v, not an object", c.shown, a)
	}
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
		n, err := c.index(h)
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
	return clause.AtomOf(unwired(text), holes, args)
}

func texts(x any) ([]string, error) {
	switch x := x.(type) {
	case []string:
		return x, nil
	case []any:
		out := make([]string, len(x))
		for i, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, fmt.Errorf("the text of an atom is strings, not %v", x)
			}
			out[i] = s
		}
		return out, nil
	}
	return nil, fmt.Errorf("the text of an atom is strings, not %v", x)
}

func onlyKey(form any) (string, any, error) {
	obj, ok := form.(map[string]any)
	if !ok || len(obj) != 1 {
		return "", nil, fmt.Errorf("a form or a term is an object of one key, not %v", form)
	}
	for k, v := range obj {
		return k, v, nil
	}
	panic("unreachable")
}

// list is x, a list of a form, as a []any.
func list(x any) ([]any, error) {
	v := reflect.ValueOf(x)
	if x == nil || v.Kind() != reflect.Slice {
		return nil, fmt.Errorf("the arguments of a construct are a list, not %v", x)
	}
	out := make([]any, v.Len())
	for i := range out {
		out[i] = v.Index(i).Interface()
	}
	return out, nil
}

// -- mark ---------------------------------------------------------------------

type marker struct {
	glue  Glue
	avoid map[string]bool
	// binders are the variables the exists written bind, each written as
	// its bound hole ?name.
	binders map[clause.Free]bool
}

// WriteClause is f, a clause of role as the tools read it (lifted), as it
// is written back into a CSDF: the one atom
// g renders of the and of its conjuncts, or of its one conjunct, so the
// clause is in g's spelling (docs/NO_BUILTIN_SYNTAX.md, Clause structure).
// A clause g does not read back as f, one conjoining an atom of another
// language, is an error; a clause of no conjunct is f.
func WriteClause(g Glue, f clause.And, role core.Role) (clause.And, error) {
	if len(f.Conjuncts) == 0 {
		return f, nil
	}
	a, err := (&marker{glue: g, avoid: freeNames(f), binders: map[clause.Free]bool{}}).atom(f.Conjuncts, role)
	if err != nil {
		return clause.And{}, err
	}
	out := clause.And{Conjuncts: []clause.Formula{a}}
	if err := carried(g, f, out, role); err != nil {
		return clause.And{}, err
	}
	return out, nil
}

// atom is the one atom g renders of the and of cs, or of its one conjunct.
func (m *marker) atom(cs []clause.Formula, role core.Role) (clause.Atom, error) {
	var terms []clause.Term
	forms := make([]any, len(cs))
	for i, c := range cs {
		form, err := m.form(c, &terms)
		if err != nil {
			return clause.Atom{}, err
		}
		forms[i] = form
	}
	form := Form{"and": forms}
	if len(forms) == 1 {
		form = forms[0].(Form)
	}
	primed := make([]bool, len(terms))
	for i, t := range terms {
		primed[i] = isPrimed(t)
	}
	w, err := m.glue.Render(withPrimed(form, primed).(Form), role, primed)
	if err != nil {
		return clause.Atom{}, err
	}
	return atomOf(m.boundAsText(w, terms), terms)
}

// boundAsText is the atom w over terms with every hole reading a binder
// written as its text ?name, the text after it as the glue gives it.
func (m *marker) boundAsText(w clause.AtomWire, terms []clause.Term) clause.AtomWire {
	out := clause.AtomWire{Text: []string{w.Text[0]}, Holes: []int{}, Primed: w.Primed}
	for i, h := range w.Holes {
		if h >= 0 && h < len(terms) {
			if v, ok := terms[h].(clause.Free); ok && m.binders[v] {
				out.Text[len(out.Text)-1] += "?" + v.Name + w.Text[i+1]
				continue
			}
		}
		out.Holes = append(out.Holes, h)
		out.Text = append(out.Text, w.Text[i+1])
	}
	return out
}

// binding is a hole of the body of a let, and the term it stands for.
type binding struct {
	hole clause.Free
	term clause.Term
}

// letOf is a with each hinted hole a hole named by its hint, primed as the
// root of its term is, and the bindings of those holes, nil when no hole
// of a is hinted. A hint naming another free hole of a, or another term,
// is renamed apart.
func letOf(a clause.Atom) (clause.Atom, []binding) {
	avoid := map[string]bool{}
	hinted := false
	for _, p := range a.Parts {
		if h, ok := p.(clause.Hole); ok {
			if h.Hint == "" {
				for _, v := range clause.FreeVars(clause.Atom{Parts: []clause.Part{h}}) {
					avoid[v.Name] = true
				}
			} else {
				hinted = true
			}
		}
	}
	if !hinted {
		return a, nil
	}
	var bindings []binding
	names := map[string]string{}
	parts := make([]clause.Part, len(a.Parts))
	for i, p := range a.Parts {
		h, ok := p.(clause.Hole)
		if !ok || h.Hint == "" {
			parts[i] = p
			continue
		}
		primed := isPrimed(h.Term)
		hole := clause.Free{Primed: primed}
		if j := slices.IndexFunc(bindings, func(b binding) bool { return reflect.DeepEqual(b.term, h.Term) }); j >= 0 {
			hole = bindings[j].hole
		} else {
			name, ok := names[h.Hint]
			if !ok || slices.ContainsFunc(bindings, func(b binding) bool { return b.hole == clause.Free{Name: name, Primed: primed} }) {
				name = fresh(avoid, h.Hint).Name
				names[h.Hint] = name
			}
			hole.Name = name
			bindings = append(bindings, binding{hole: hole, term: h.Term})
		}
		parts[i] = clause.Hole{Term: hole}
	}
	return clause.Atom{Parts: parts}, bindings
}

// let is the form of a let of the atom body, its holes bound as bindings
// say, its terms the arguments terms gathers.
func (m *marker) let(body clause.Atom, bindings []binding, terms *[]clause.Term) (Form, error) {
	b, err := m.form(body, terms)
	if err != nil {
		return nil, err
	}
	bs := make([]any, len(bindings))
	for i, x := range bindings {
		t, err := termForm(x.term, terms)
		if err != nil {
			return nil, err
		}
		bs[i] = map[string]any{"hole": indexOf(terms, x.hole), "primed": x.hole.Primed, "term": t}
	}
	return Form{"let": map[string]any{letFields[0]: b, letFields[1]: bs}}, nil
}

// isPrimed says whether t is a value after the step: the variable it
// starts from is primed.
func isPrimed(t clause.Term) bool {
	f, ok := clause.Root(t).(clause.Free)
	return ok && f.Primed
}

// withPrimed is form with each atom in it over arguments primed as primed
// says.
func withPrimed(form any, primed []bool) any {
	switch x := form.(type) {
	case map[string]any:
		if a, ok := x["atom"].(map[string]any); ok && len(x) == 1 {
			b := map[string]any{}
			for k, v := range a {
				b[k] = v
			}
			b["primed"] = primed
			return Form{"atom": b}
		}
		out := Form{}
		for k, v := range x {
			out[k] = withPrimed(v, primed)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = withPrimed(v, primed)
		}
		return out
	}
	return form
}

// atomOf is the atom w, its argument N reading terms[N].
func atomOf(w clause.AtomWire, terms []clause.Term) (clause.Atom, error) {
	var order []int
	renumbered := make([]int, len(w.Holes))
	for i, h := range w.Holes {
		if h < 0 || h >= len(terms) {
			return clause.Atom{}, fmt.Errorf("the glue rendered an atom reading the argument %d of %d", h, len(terms))
		}
		if !slices.Contains(order, h) {
			order = append(order, h)
		}
		renumbered[i] = slices.Index(order, h)
	}
	args := make([]clause.Term, len(order))
	for i, h := range order {
		args[i] = terms[h]
	}
	return clause.AtomOf(unwired(w.Text), renumbered, args)
}

// unwired are the pieces of an atom's text as a glue gives them, without
// the space that starts a piece after a hole before a character that could
// continue a name: the space that ends the hole (clause.AtomWire), which
// the printer writes again.
func unwired(pieces []string) []string {
	out := slices.Clone(pieces)
	for i := 1; i < len(out); i++ {
		if rest, ok := strings.CutPrefix(out[i], " "); ok && rest != "" && ident.IsRune([]rune(rest)[0]) {
			out[i] = rest
		}
	}
	return out
}

// form is the form of the conjunct c, its terms the arguments terms
// gathers.
func (m *marker) form(c clause.Formula, terms *[]clause.Term) (Form, error) {
	switch c := c.(type) {
	case clause.Atom:
		if body, bindings := letOf(c); bindings != nil {
			return m.let(body, bindings, terms)
		}
		w, ts, err := clause.Wire(c)
		if err != nil {
			return nil, err
		}
		holes := make([]any, len(w.Holes))
		for i, h := range w.Holes {
			holes[i] = indexOf(terms, ts[h])
		}
		text := make([]any, len(w.Text))
		for i, t := range w.Text {
			text[i] = t
		}
		return Form{"atom": map[string]any{"text": text, "holes": holes, "primed": []bool{}}}, nil
	case clause.Exists:
		v := fresh(m.avoid, c.Hint)
		m.binders[v] = true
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
	case clause.Apply:
		// An apply has no marker: what parsing gives is never one, so the
		// glue is sent the plain atom of its post (docs/NO_BUILTIN_SYNTAX.md).
		return m.form(c.Post, terms)
	case clause.Promote:
		return m.promote(c, terms)
	case clause.AnyValue:
		return Form{"any_value": map[string]any{anyValueFields[0]: indexOf(terms, c.Var), anyValueFields[1]: c.Type}}, nil
	case clause.Builtin:
		if c.Op == clause.OpInputs {
			idx := make([]any, len(c.Args))
			for i, t := range c.Args {
				idx[i] = indexOf(terms, t)
			}
			return Form{"inputs": map[string]any{"function": c.Function, "in": idx[:c.Inputs], "fields": idx[c.Inputs:]}}, nil
		}
		args := []any{}
		for _, t := range c.Args {
			a, err := termForm(t, terms)
			if err != nil {
				return nil, err
			}
			args = append(args, a)
		}
		for _, s := range c.States {
			args = append(args, s)
		}
		return Form{string(c.Op): args}, nil
	}
	return nil, fmt.Errorf("no conjunct %#v", c)
}

// termForm is the TERM of t, a literal as a value, an access as an index
// or a field of the TERMs it is made of, and any other term as the
// argument it is among terms.
func termForm(t clause.Term, terms *[]clause.Term) (map[string]any, error) {
	switch t := t.(type) {
	case clause.Lit:
		d := json.NewDecoder(bytes.NewReader([]byte(t.Text)))
		d.UseNumber()
		var v any
		if err := d.Decode(&v); err != nil {
			return nil, err
		}
		return map[string]any{"value": v}, nil
	case clause.Index:
		m, err := termForm(t.Map, terms)
		if err != nil {
			return nil, err
		}
		k, err := termForm(t.Key, terms)
		if err != nil {
			return nil, err
		}
		return map[string]any{"index": map[string]any{indexFields[0]: m, indexFields[1]: k}}, nil
	case clause.Field:
		of, err := termForm(t.Of, terms)
		if err != nil {
			return nil, err
		}
		return map[string]any{"field": map[string]any{fieldFields[0]: of, fieldFields[1]: t.Name}}, nil
	}
	return map[string]any{"arg": indexOf(terms, t)}, nil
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

// promote is the form of the next-state term p: its body the plain atom
// of its apply, as for any apply, and its local states.
func (m *marker) promote(p clause.Promote, terms *[]clause.Term) (Form, error) {
	fields := map[string]any{}
	var err error
	if fields["map"], err = termForm(p.Map, terms); err != nil {
		return nil, err
	}
	if fields["key"], err = termForm(p.Key, terms); err != nil {
		return nil, err
	}
	if p.Source != "" {
		fields["source"] = p.Source
	}
	if p.Target != "" {
		fields["target"] = p.Target
	}
	if p.Op != clause.OpRemove {
		if len(p.Body.Conjuncts) != 1 {
			return nil, fmt.Errorf("a %s of %d conjuncts has no form, its body being one next-state function", p.Op, len(p.Body.Conjuncts))
		}
		if fields["body"], err = m.form(p.Body.Conjuncts[0], terms); err != nil {
			return nil, err
		}
	}
	return Form{string(p.Op): fields}, nil
}
