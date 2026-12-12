package clause

import (
	"errors"
	"fmt"
)

// WriteAtom is the text of the atom a as a diagram holds it, which Parse
// reads back as a: its text, escaped where Parse would read syntax, and its
// holes as $name. It is how a tool writes an atom its glue wrote, or one it
// read; a construct, a conjunction of atoms or a hole holding no variable
// is the glue's to write (docs/NO_BUILTIN_SYNTAX.md), so a hole only
// ${…} could write is an error wrapping ErrGlueSpelled.
func WriteAtom(a Atom) (string, error) {
	pr := &printer{avoid: map[string]bool{}, free: FreeName}
	for i, p := range a.Parts {
		h, ok := p.(Hole)
		if !ok {
			continue
		}
		v, isVar := h.Term.(Free)
		next := rune(0)
		if i+1 < len(a.Parts) {
			if t, ok := a.Parts[i+1].(Text); ok {
				next = firstRune(string(t))
			}
		}
		if WrittenAsTermHole(v.Name, v.Primed, isVar, next) {
			return "", fmt.Errorf("clause.WriteAtom: %w", ErrGlueSpelled)
		}
	}
	return pr.atom(a, 0)
}

// ErrNotWritten is the failure of WrittenText on a clause that is not one
// atom: a construct or a conjunction, which its glue writes as one atom.
var ErrNotWritten = errors.New("the clause is no one atom: its glue writes it")

// WrittenText is the text of f, a clause as its glue wrote it, as a diagram
// holds it: "" for a clause of no conjunct, WriteAtom of its one atom, and
// an error wrapping ErrNotWritten for any other clause, which the tools do
// not write.
func WrittenText(f And) (string, error) {
	switch len(f.Conjuncts) {
	case 0:
		return "", nil
	case 1:
		if a, ok := f.Conjuncts[0].(Atom); ok {
			return WriteAtom(a)
		}
	}
	return "", fmt.Errorf("clause.WrittenText: %w", ErrNotWritten)
}
