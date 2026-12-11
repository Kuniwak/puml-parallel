package clause

import (
	"reflect"
	"slices"
)

// MapTerm rebuilds t bottom-up, replacing each variable (Free or Bound) by
// what leaf gives for it; a literal is no variable and stays. depth is the number of binders t sits under, and
// leaf is told it, so that it can tell a Bound that points outside from one
// that does not.
func MapTerm(t Term, depth int, leaf func(v Term, depth int) Term) Term {
	switch t := t.(type) {
	case Free, Bound:
		return leaf(t, depth)
	case Lit:
		return t
	case Index:
		return Index{Map: MapTerm(t.Map, depth, leaf), Key: MapTerm(t.Key, depth, leaf)}
	case Field:
		return Field{Of: MapTerm(t.Of, depth, leaf), Name: t.Name}
	case App:
		return App{Fn: t.Fn, Args: mapTermList(t.Args, depth, leaf)}
	}
	panic("clause.MapTerm: unknown term")
}

func mapTermList(ts []Term, depth int, leaf func(v Term, depth int) Term) []Term {
	out := make([]Term, len(ts))
	for i, t := range ts {
		out[i] = MapTerm(t, depth, leaf)
	}
	return out
}

// MapFormula rebuilds f, replacing each variable of each of its terms
// through leaf as MapTerm does; depth counts the binders of f a term sits
// under, starting from depth.
func MapFormula(f Formula, depth int, leaf func(v Term, depth int) Term) Formula {
	switch f := f.(type) {
	case And:
		return mapAnd(f, depth, leaf)
	case Exists:
		return Exists{Hint: f.Hint, Type: f.Type, Body: mapAnd(f.Body, depth+1, leaf)}
	case Atom:
		parts := make([]Part, len(f.Parts))
		for i, p := range f.Parts {
			if h, ok := p.(Hole); ok {
				parts[i] = Hole{Term: MapTerm(h.Term, depth, leaf), Hint: h.Hint}
			} else {
				parts[i] = p
			}
		}
		return Atom{Parts: parts}
	case AnyValue:
		return AnyValue{Var: MapTerm(f.Var, depth, leaf), Type: f.Type}
	case Builtin:
		return Builtin{Op: f.Op, Args: mapTermList(f.Args, depth, leaf), States: f.States, Function: f.Function, Inputs: f.Inputs}
	case Apply:
		return mapApply(f, depth, leaf)
	case Promote:
		return mapPromote(f, depth, leaf)
	}
	panic("clause.MapFormula: unknown formula")
}

// mapApply is f with every name it reads or binds mapped through leaf, its
// keys as they are.
func mapApply(f Apply, depth int, leaf func(v Term, depth int) Term) Apply {
	out := make([]Output, len(f.Out))
	for i, o := range f.Out {
		out[i] = Output{Var: MapTerm(o.Var, depth, leaf), Key: o.Key}
	}
	copies := make([]Copy, len(f.Copies))
	for i, c := range f.Copies {
		copies[i] = Copy{To: MapTerm(c.To, depth, leaf), From: MapTerm(c.From, depth, leaf)}
	}
	reads := make([]Read, len(f.Reads))
	for i, r := range f.Reads {
		reads[i] = Read{Key: r.Key, Holes: mapTermList(r.Holes, depth, leaf)}
	}
	return Apply{
		Post:      MapFormula(f.Post, depth, leaf).(Atom),
		Out:       out,
		Unchanged: mapTermList(f.Unchanged, depth, leaf),
		Copies:    copies,
		Reads:     reads,
	}
}

func mapAnd(f And, depth int, leaf func(v Term, depth int) Term) And {
	cs := make([]Formula, len(f.Conjuncts))
	for i, c := range f.Conjuncts {
		cs[i] = MapFormula(c, depth, leaf)
	}
	return And{Conjuncts: cs}
}

// EachVar calls visit on each variable of f, in order of appearance, with
// the number of binders it sits under.
func EachVar(f Formula, visit func(v Term, depth int)) {
	MapFormula(f, 0, func(v Term, depth int) Term { visit(v, depth); return v })
}

// Args are the terms the atom reads, its holes in order (docs/CLAUSE_DESIGN.md,
// P9); a term read twice is there twice.
func (a Atom) Args() []Term {
	var args []Term
	for _, p := range a.Parts {
		if h, ok := p.(Hole); ok {
			args = append(args, h.Term)
		}
	}
	return args
}

// FreeVars are the free variables of f in order of appearance, each once.
func FreeVars(f Formula) []Free {
	var vs []Free
	seen := map[Free]bool{}
	EachVar(f, func(v Term, _ int) {
		if fv, ok := v.(Free); ok && !seen[fv] {
			seen[fv] = true
			vs = append(vs, fv)
		}
	})
	return vs
}

// FreeVarsOfTerms are the free variables ts read, at any depth, in order
// of appearance, each once.
func FreeVarsOfTerms(ts []Term) []Free {
	var vs []Free
	seen := map[Free]bool{}
	for _, t := range ts {
		MapTerm(t, 0, func(v Term, _ int) Term {
			if fv, ok := v.(Free); ok && !seen[fv] {
				seen[fv] = true
				vs = append(vs, fv)
			}
			return v
		})
	}
	return vs
}

// EachTerm calls visit on each term f's conjuncts read, outermost first: an
// atom's holes, a builtin's arguments and an apply's terms, under any ∃.
func EachTerm(f Formula, visit func(Term)) {
	switch f := f.(type) {
	case And:
		for _, c := range f.Conjuncts {
			EachTerm(c, visit)
		}
	case Exists:
		EachTerm(f.Body, visit)
	case Atom:
		for _, a := range f.Args() {
			visit(a)
		}
	case Builtin:
		for _, a := range f.Args {
			visit(a)
		}
	case AnyValue:
		visit(f.Var)
	case Apply:
		for _, t := range applyTerms(f) {
			visit(t)
		}
	case Promote:
		visit(f.Map)
		visit(f.Key)
		EachTerm(f.Body, visit)
	}
}

// applyTerms are the terms of f: its atom's holes, then the variables it
// binds, then those of its hints.
func applyTerms(f Apply) []Term {
	ts := append([]Term{}, f.Post.Args()...)
	for _, o := range f.Out {
		ts = append(ts, o.Var)
	}
	ts = append(ts, f.Unchanged...)
	for _, c := range f.Copies {
		ts = append(ts, c.To, c.From)
	}
	for _, r := range f.Reads {
		ts = append(ts, r.Holes...)
	}
	return ts
}

// EachAtom calls visit on each atom of f, in order, under any ∃, an
// apply's post among them.
func EachAtom(f Formula, visit func(Atom)) {
	switch f := f.(type) {
	case And:
		for _, c := range f.Conjuncts {
			EachAtom(c, visit)
		}
	case Exists:
		EachAtom(f.Body, visit)
	case Atom:
		visit(f)
	case Apply:
		visit(f.Post)
	case Promote:
		EachAtom(f.Body, visit)
	}
}

// PrimedNames are the names of the primed free variables of f, the
// variables it names after the step, in order of appearance, each once: a
// primed variable anywhere in a term counts, a key or an argument of a
// function included.
func PrimedNames(f Formula) []string {
	var names []string
	for _, v := range FreeVars(f) {
		if v.Primed && !slices.Contains(names, v.Name) {
			names = append(names, v.Name)
		}
	}
	return names
}

// BinderHints are the hints of the ∃s of f, outermost first, each once: the
// names an author gave the variables f binds.
func BinderHints(f Formula) []string {
	var hints []string
	var walk func(Formula)
	walk = func(f Formula) {
		switch f := f.(type) {
		case And:
			for _, c := range f.Conjuncts {
				walk(c)
			}
		case Exists:
			if !slices.Contains(hints, f.Hint) {
				hints = append(hints, f.Hint)
			}
			walk(f.Body)
		}
	}
	walk(f)
	return hints
}

// FunctionNames are the names of the environment functions f applies, in
// order of appearance, each once.
func FunctionNames(f Formula) []string {
	var names []string
	var term func(Term)
	term = func(t Term) {
		switch t := t.(type) {
		case Index:
			term(t.Map)
			term(t.Key)
		case Field:
			term(t.Of)
		case App:
			if !slices.Contains(names, t.Fn) {
				names = append(names, t.Fn)
			}
			for _, a := range t.Args {
				term(a)
			}
		}
	}
	EachTerm(f, term)
	return names
}

// InputFunctions are the @inputs of f, in order, under any ∃.
func InputFunctions(f Formula) []Builtin {
	var out []Builtin
	switch f := f.(type) {
	case And:
		for _, c := range f.Conjuncts {
			out = append(out, InputFunctions(c)...)
		}
	case Exists:
		out = InputFunctions(f.Body)
	case Builtin:
		if f.Op == OpInputs {
			out = []Builtin{f}
		}
	}
	return out
}

// Hinted is f with each hole of its atoms reading a variable named says,
// hinted by that variable's name, so that a substitution into it keeps the
// name it replaces (Hole).
func Hinted(f And, named func(v Free) bool) And {
	cs := make([]Formula, len(f.Conjuncts))
	for i, c := range f.Conjuncts {
		switch c := c.(type) {
		case Atom:
			parts := make([]Part, len(c.Parts))
			for j, p := range c.Parts {
				if h, ok := p.(Hole); ok {
					if v, ok := h.Term.(Free); ok && named(v) {
						p = Hole{Term: v, Hint: v.Name}
					}
				}
				parts[j] = p
			}
			cs[i] = Atom{Parts: parts}
		case Exists:
			cs[i] = Exists{Hint: c.Hint, Type: c.Type, Body: Hinted(c.Body, named)}
		default:
			cs[i] = c
		}
	}
	return And{Conjuncts: cs}
}

// HintedAccesses is f with each hole of its atoms holding an access, an
// Index or a Field, and no hint, hinted by the access's last name: the
// field's, else the name of the map it reads at its root, renamed apart
// from the names the access reads (Fresh), so that a writer writes it as a
// let of a hole of that name (docs/NO_BUILTIN_SYNTAX.md,
// Implementation order, item 14). A hole whose root is no free variable is
// left as it is.
func HintedAccesses(f And) And {
	cs := make([]Formula, len(f.Conjuncts))
	for i, c := range f.Conjuncts {
		switch c := c.(type) {
		case Atom:
			parts := make([]Part, len(c.Parts))
			for j, p := range c.Parts {
				if h, ok := p.(Hole); ok && h.Hint == "" {
					if name, ok := AccessName(h.Term); ok {
						reads := map[string]bool{}
						for _, v := range FreeVars(Atom{Parts: []Part{h}}) {
							reads[v.Name] = true
						}
						p = Hole{Term: h.Term, Hint: Fresh(reads, name)}
					}
				}
				parts[j] = p
			}
			cs[i] = Atom{Parts: parts}
		case Exists:
			cs[i] = Exists{Hint: c.Hint, Type: c.Type, Body: HintedAccesses(c.Body)}
		case And:
			cs[i] = HintedAccesses(c)
		default:
			cs[i] = c
		}
	}
	return And{Conjuncts: cs}
}

// AccessName is the last name of the access t: its field's, else its
// root's; ok false when t is no access or its root no free variable.
func AccessName(t Term) (string, bool) {
	switch t := t.(type) {
	case Field:
		return t.Name, true
	case Index:
		root, ok := Root(t).(Free)
		return root.Name, ok
	}
	return "", false
}

// Binding is a hole a let binds, and the term it stands for.
type Binding struct {
	Hole Free
	Term Term
}

// InputsLet is b, an inputs, with each of the terms it gives its function
// that is an access a hole named by the access's last name (AccessName)
// apart from the names b reads, primed as the root of the access is, one
// hole for accesses alike as a let of an atom gives them, and
// the bindings of those holes, nil when no given term is an access:
// promotion's substitution into a local input function, written as a let
// (docs/NO_BUILTIN_SYNTAX.md, Implementation order, item 14).
func InputsLet(b Builtin) (Builtin, []Binding) {
	avoid := map[string]bool{}
	for _, v := range FreeVars(And{Conjuncts: []Formula{b}}) {
		avoid[v.Name] = true
	}
	var bindings []Binding
	args := slices.Clone(b.Args)
	for i, t := range args[:b.Inputs] {
		name, ok := AccessName(t)
		if !ok {
			continue
		}
		if j := slices.IndexFunc(bindings, func(x Binding) bool { return reflect.DeepEqual(x.Term, t) }); j >= 0 {
			args[i] = bindings[j].Hole
			continue
		}
		root, _ := Root(t).(Free)
		name = Fresh(avoid, name)
		avoid[name] = true
		hole := Free{Name: name, Primed: root.Primed}
		bindings = append(bindings, Binding{Hole: hole, Term: t})
		args[i] = hole
	}
	if bindings == nil {
		return b, nil
	}
	b.Args = args
	return b, bindings
}

// AtomLet is a with each hinted hole a hole named by its hint, primed as
// the root of its term is, one hole for terms alike, and the bindings of
// those holes, nil when no hole of a is hinted. A hint naming another free
// hole of a, or another term, is renamed apart (Fresh).
func AtomLet(a Atom) (Atom, []Binding) {
	avoid := map[string]bool{}
	hinted := false
	for _, p := range a.Parts {
		if _, ok := HintedHole(p); ok {
			hinted = true
		} else if h, ok := p.(Hole); ok {
			for _, v := range FreeVars(Atom{Parts: []Part{h}}) {
				avoid[v.Name] = true
			}
		}
	}
	if !hinted {
		return a, nil
	}
	var bindings []Binding
	names := map[string]string{}
	parts := make([]Part, len(a.Parts))
	for i, p := range a.Parts {
		h, ok := HintedHole(p)
		if !ok {
			parts[i] = p
			continue
		}
		root, _ := Root(h.Term).(Free)
		hole := Free{Primed: root.Primed}
		if j := slices.IndexFunc(bindings, func(b Binding) bool { return reflect.DeepEqual(b.Term, h.Term) }); j >= 0 {
			hole = bindings[j].Hole
		} else {
			name, ok := names[h.Hint]
			if !ok || slices.ContainsFunc(bindings, func(b Binding) bool { return b.Hole == Free{Name: name, Primed: root.Primed} }) {
				name = Fresh(avoid, h.Hint)
				avoid[name] = true
				names[h.Hint] = name
			}
			hole.Name = name
			bindings = append(bindings, Binding{Hole: hole, Term: h.Term})
		}
		parts[i] = Hole{Term: hole}
	}
	return Atom{Parts: parts}, bindings
}

// CalledApplications is f with each hole of its atoms applying a function
// of the environment, ${f(x)}, written as the language's call of it in the
// atom's text, f($x), each argument a hole and each literal argument its
// text, so that the tools read it as they read any atom, opaque
// (docs/NO_BUILTIN_SYNTAX.md, Implementation order, item 14).
func CalledApplications(f And) And {
	cs := make([]Formula, len(f.Conjuncts))
	for i, c := range f.Conjuncts {
		switch c := c.(type) {
		case Atom:
			var parts []Part
			for _, p := range c.Parts {
				if h, ok := p.(Hole); ok {
					if app, ok := h.Term.(App); ok {
						parts = append(parts, CallParts(app)...)
						continue
					}
				}
				parts = append(parts, p)
			}
			cs[i] = Atom{Parts: MergedText(parts)}
		case Exists:
			cs[i] = Exists{Hint: c.Hint, Type: c.Type, Body: CalledApplications(c.Body)}
		case And:
			cs[i] = CalledApplications(c)
		default:
			cs[i] = c
		}
	}
	return And{Conjuncts: cs}
}

// CallParts are the parts writing the call app: its function's name, then
// its arguments, each a hole, the text of a literal, or a call itself.
func CallParts(app App) []Part {
	parts := []Part{Text(app.Fn + "(")}
	for i, a := range app.Args {
		if i > 0 {
			parts = append(parts, Text(", "))
		}
		switch a := a.(type) {
		case Lit:
			parts = append(parts, Text(a.Text))
		case App:
			parts = append(parts, CallParts(a)...)
		default:
			parts = append(parts, Hole{Term: a})
		}
	}
	return append(parts, Text(")"))
}

// MergedText is ps with each run of texts one text.
func MergedText(ps []Part) []Part {
	var out []Part
	for _, p := range ps {
		if t, ok := p.(Text); ok && len(out) > 0 {
			if last, ok := out[len(out)-1].(Text); ok {
				out[len(out)-1] = last + t
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// AppliedInConstruct is the first builtin of f, nested in an ∃ or not,
// one of whose arguments applies a function of the environment, and the
// name of that function: a construct holds no call, which only an atom of
// the glue's language writes (docs/NO_BUILTIN_SYNTAX.md, Implementation
// order, item 14). ok is false when no builtin of f applies one.
func AppliedInConstruct(f And) (b Builtin, fn string, ok bool) {
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case Builtin:
			for _, a := range c.Args {
				if fn, ok := AppliedIn(a); ok {
					return c, fn, true
				}
			}
		case Exists:
			if b, fn, ok := AppliedInConstruct(c.Body); ok {
				return b, fn, true
			}
		case And:
			if b, fn, ok := AppliedInConstruct(c); ok {
				return b, fn, true
			}
		}
	}
	return Builtin{}, "", false
}

// AppliedIn is the name of the first function t applies, ok false when t
// applies none.
func AppliedIn(t Term) (string, bool) {
	switch t := t.(type) {
	case App:
		return t.Fn, true
	case Index:
		if fn, ok := AppliedIn(t.Map); ok {
			return fn, true
		}
		return AppliedIn(t.Key)
	case Field:
		return AppliedIn(t.Of)
	}
	return "", false
}

// WrittenLiterals is f with each hole of its atoms holding a literal, ${3},
// written as the literal's text in the atom, 3, which the glue reads in
// its language (docs/NO_BUILTIN_SYNTAX.md, Implementation order, item 14).
func WrittenLiterals(f And) And {
	cs := make([]Formula, len(f.Conjuncts))
	for i, c := range f.Conjuncts {
		switch c := c.(type) {
		case Atom:
			parts := make([]Part, len(c.Parts))
			for j, p := range c.Parts {
				if h, ok := p.(Hole); ok {
					if lit, ok := h.Term.(Lit); ok {
						p = Text(lit.Text)
					}
				}
				parts[j] = p
			}
			cs[i] = Atom{Parts: MergedText(parts)}
		case Exists:
			cs[i] = Exists{Hint: c.Hint, Type: c.Type, Body: WrittenLiterals(c.Body)}
		case And:
			cs[i] = WrittenLiterals(c)
		default:
			cs[i] = c
		}
	}
	return And{Conjuncts: cs}
}
