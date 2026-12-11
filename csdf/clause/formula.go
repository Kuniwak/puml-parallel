package clause

import "fmt"

// Formula is a clause: a conjunction of atoms, builtins and ∃.
type Formula interface{ isFormula() }

// And is the conjunction of its conjuncts; none is true.
type And struct{ Conjuncts []Formula }

// Exists binds one variable in Body, where it is Bound{0}. Authors write
// it, as @exists(x : T) (…), and tools write it too, when hiding binds a
// field or promotion chains two moves (docs/CLAUSE_DESIGN.md). Hint is the
// name the variable is written with, the author's or one a tool gives, and
// is printed with when that captures nothing, empty for none, which Print
// names by a rule of its own; it carries no meaning, and two formulas that
// differ only in hints are α-equivalent, though written apart. Type names the type the variable
// ranges over (docs/CLAUSE_DESIGN.md, P16); it carries meaning.
type Exists struct {
	Hint string
	Type string
	Body And
}

// Atom is text that a language interprets, with holes for the values it
// reads.
type Atom struct{ Parts []Part }

// Part is a piece of an atom: Text, or a Hole.
type Part interface{ isPart() }

// Text is literal text of an atom, without escapes.
type Text string

// Hole is a term an atom reads. Hint is the name of the hole the term
// replaces, which the tools write the term's binding by (a let,
// docs/NO_BUILTIN_SYNTAX.md, Constructs), empty for none; it carries no
// meaning, and two formulas that differ only in hints are α-equivalent.
type Hole struct {
	Term Term
	Hint string
}

func (Text) isPart() {}
func (Hole) isPart() {}

// AnyValue says the variable after the step Var, a primed Free, takes any
// value of the type Type (docs/NO_BUILTIN_SYNTAX.md, Posts). Only a glue
// spells it.
type AnyValue struct {
	Var  Term
	Type string
}

// Apply is an edge's post in next-state-func mode
// (docs/NEXT_STATE_FUNCTIONS.md, Its internal form): Post, the author's
// atom, whose holes are what it reads; Out, the name after the step each key
// of a returned record binds; and the edge's hints. Only the parser writes
// it, from the post and the edge's hint lines, and it has no marker
// (docs/NO_BUILTIN_SYNTAX.md, Constructs). Its names are renamed by
// substitution; its keys, text of the glue, never are.
type Apply struct {
	Post      Atom
	Out       []Output
	Unchanged []Term
	Copies    []Copy
	Reads     []Read
}

// Output binds the value a returned record holds at Key to Var: a primed
// Free, a state variable after the step, or an unprimed one, a sent field
// of the event naming no state variable.
type Output struct {
	Var Term
	Key string
}

// Copy says every returned state holds as To the value From had before the
// step.
type Copy struct{ To, From Term }

// Read says the value at Key depends on the holes Holes and no other.
type Read struct {
	Key   string
	Holes []Term
}

func (AnyValue) isFormula() {}
func (Apply) isFormula()    {}
func (And) isFormula()      {}
func (Exists) isFormula()   {}
func (Atom) isFormula()     {}

// Applies are the applies among the conjuncts of c, in order.
func Applies(c And) []Apply {
	var out []Apply
	for _, f := range Flat(c) {
		if a, ok := f.(Apply); ok {
			out = append(out, a)
		}
	}
	return out
}

// HintedApplies are the applies of post holding hints, at its top or in
// the body of a next-state term, in order: those whose hints are the
// directive lines of post's edge (docs/NEXT_STATE_FUNCTIONS.md, Its
// internal form).
func HintedApplies(post And) []Apply {
	var out []Apply
	for _, c := range Flat(post) {
		applies := Applies(AndOf(c))
		if t, ok := c.(Promote); ok {
			applies = Applies(t.Body)
		}
		for _, a := range applies {
			if a.Hinted() {
				out = append(out, a)
			}
		}
	}
	return out
}

// OneHintedApply is the one apply of post holding hints (HintedApplies),
// ok false when it holds none. Two or more, which a composition gives,
// are an error: their hints are not written as one edge's lines yet.
func OneHintedApply(post And) (a Apply, ok bool, err error) {
	hinted := HintedApplies(post)
	switch len(hinted) {
	case 0:
		return Apply{}, false, nil
	case 1:
		return hinted[0], true, nil
	}
	return Apply{}, false, fmt.Errorf("the hints of %d next-state functions on one edge are not written yet", len(hinted))
}

// Hinted says whether a holds a hint.
func (a Apply) Hinted() bool { return len(a.Unchanged) > 0 || len(a.Copies) > 0 || len(a.Reads) > 0 }

// Flat are the conjuncts of c, those of a nested And in their place.
func Flat(c And) []Formula {
	var out []Formula
	for _, f := range c.Conjuncts {
		if inner, ok := f.(And); ok {
			out = append(out, Flat(inner)...)
			continue
		}
		out = append(out, f)
	}
	return out
}

// MapConjuncts is the and of each conjunct of Flat(f) as each maps it, in
// its place; an error of each is the error.
func MapConjuncts(f And, each func(Formula) (Formula, error)) (And, error) {
	var out And
	for _, c := range Flat(f) {
		mapped, err := each(c)
		if err != nil {
			return And{}, err
		}
		out.Conjuncts = append(out.Conjuncts, mapped)
	}
	return out, nil
}

// HintedHole is p as a hole whose term a hint names, ok false for any other
// part.
func HintedHole(p Part) (Hole, bool) {
	h, ok := p.(Hole)
	return h, ok && h.Hint != ""
}

// AndOf is the conjunction of fs, in their order.
func AndOf(fs ...Formula) And { return And{Conjuncts: fs} }

// TextAtom is the atom of the one text text, which has no hole.
func TextAtom(text string) Atom { return Atom{Parts: []Part{Text(text)}} }
