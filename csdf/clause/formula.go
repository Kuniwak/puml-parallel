package clause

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

func (AnyValue) isFormula() {}
func (And) isFormula()      {}
func (Exists) isFormula()   {}
func (Atom) isFormula()     {}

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
