package clause

import "reflect"

// Normalize is f in normal form: conjunctions flattened into one And, the
// text of each atom merged and never empty, and no empty list where nil
// says the same. Print and AlphaEqual are defined on it: Print(f) is
// Print(Normalize(f)), and Parse(Print(f)) is α-equivalent to f.
func Normalize(f Formula) And {
	return And{Conjuncts: normalConjuncts(f, nil)}
}

func normalConjuncts(f Formula, out []Formula) []Formula {
	switch f := f.(type) {
	case And:
		for _, c := range f.Conjuncts {
			out = normalConjuncts(c, out)
		}
		return out
	case Exists:
		return append(out, Exists{Hint: f.Hint, Type: f.Type, Body: Normalize(f.Body)})
	case Atom:
		return append(out, normalAtom(f))
	case AnyValue:
		return append(out, AnyValue{Var: normalTerm(f.Var), Type: f.Type})
	case Builtin:
		return append(out, Builtin{Op: f.Op, Args: normalTerms(f.Args), States: f.States, Function: f.Function, Inputs: f.Inputs})
	case Apply:
		return append(out, normalApply(f))
	case Promote:
		return append(out, Promote{Op: f.Op, Body: Normalize(f.Body), Map: normalTerm(f.Map), Key: normalTerm(f.Key), Source: f.Source, Target: f.Target, Locals: f.Locals})
	}
	panic("clause.Normalize: unknown formula")
}

// normalApply is f with its atom and terms in normal form and nil for each
// empty list.
func normalApply(f Apply) Apply {
	n := Apply{Post: normalAtom(f.Post), Unchanged: normalTerms(f.Unchanged)}
	for _, o := range f.Out {
		n.Out = append(n.Out, Output{Var: normalTerm(o.Var), Key: o.Key})
	}
	for _, c := range f.Copies {
		n.Copies = append(n.Copies, Copy{To: normalTerm(c.To), From: normalTerm(c.From)})
	}
	for _, r := range f.Reads {
		n.Reads = append(n.Reads, Read{Key: r.Key, Holes: normalTerms(r.Holes)})
	}
	return n
}

func normalAtom(a Atom) Atom {
	var parts []Part
	for _, p := range a.Parts {
		switch p := p.(type) {
		case Text:
			if p == "" {
				continue
			}
			if n := len(parts); n > 0 {
				if prev, ok := parts[n-1].(Text); ok {
					parts[n-1] = prev + p
					continue
				}
			}
			parts = append(parts, p)
		case Hole:
			parts = append(parts, Hole{Term: normalTerm(p.Term), Hint: p.Hint})
		}
	}
	return Atom{Parts: parts}
}

func normalTerm(t Term) Term {
	switch t := t.(type) {
	case Index:
		return Index{Map: normalTerm(t.Map), Key: normalTerm(t.Key)}
	case Field:
		return Field{Of: normalTerm(t.Of), Name: t.Name}
	case App:
		return App{Fn: t.Fn, Args: normalTerms(t.Args)}
	}
	return t
}

func normalTerms(ts []Term) []Term {
	if len(ts) == 0 {
		return nil
	}
	out := make([]Term, len(ts))
	for i, t := range ts {
		out[i] = normalTerm(t)
	}
	return out
}

// EqualAsWritten reports whether a and b are one clause as written: equal
// as data, the hints of their binders and the order of their conjuncts
// included, with no normal form taken. A clause of no conjunct is true
// however its list is held, nil or empty, as both are written alike.
func EqualAsWritten(a, b And) bool {
	return len(a.Conjuncts) == 0 && len(b.Conjuncts) == 0 || reflect.DeepEqual(a, b)
}

// AlphaEqual reports whether a and b are the same clause: equal in normal
// form, whatever the hints of their binders.
func AlphaEqual(a, b Formula) bool {
	return reflect.DeepEqual(withoutHints(Normalize(a)), withoutHints(Normalize(b)))
}

func withoutHints(f And) And {
	cs := make([]Formula, len(f.Conjuncts))
	for i, c := range f.Conjuncts {
		switch x := c.(type) {
		case Exists:
			c = Exists{Type: x.Type, Body: withoutHints(x.Body)}
		case Atom:
			parts := make([]Part, len(x.Parts))
			for j, p := range x.Parts {
				if h, ok := p.(Hole); ok {
					p = Hole{Term: h.Term}
				}
				parts[j] = p
			}
			c = Atom{Parts: parts}
		}
		cs[i] = c
	}
	return And{Conjuncts: cs}
}
