package rendering

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Conjuncts is how many conjuncts g reads f, a clause of role written in
// the language recorded, as: the operands of the and at the top
// of the form g lifts of f, its text whole; 1 when g lifts no and of it,
// or nothing. A recorded language other than g's is refused
// (core.ResolveLanguage), and so is a clause holding the tools' own syntax,
// a builtin or an ∃, which no glue reads.
func Conjuncts(g Glue, f clause.And, role core.Role, recorded core.Language) (int, error) {
	if _, err := core.ResolveLanguage(&recorded, g.Language().Name); err != nil {
		return 0, err
	}
	whole, err := wholeAtom(f)
	if err != nil {
		return 0, err
	}
	w, _, err := clause.Wire(whole)
	if err != nil {
		return 0, err
	}
	form, ok, err := g.Lift(w, role, recorded.Version)
	switch {
	case err != nil:
		return 0, err
	case !ok:
		return 1, nil
	}
	name, args, err := onlyKey(form)
	switch {
	case err != nil:
		return 0, err
	case name != "and":
		return 1, nil
	}
	operands, err := list(args)
	if err != nil {
		return 0, err
	}
	return len(operands), nil
}

// wholeAtom is f as the one atom its text is, the conjuncts the clause
// syntax reads joined again as they are written.
func wholeAtom(f clause.And) (clause.Atom, error) {
	var whole clause.Atom
	for i, c := range f.Conjuncts {
		a, ok := c.(clause.Atom)
		if !ok {
			return clause.Atom{}, errors.New("the clause holds the tools' own syntax, a builtin or an ∃, which no glue reads: rewrite it by csdflint -rewrite first")
		}
		if i > 0 {
			whole.Parts = append(whole.Parts, clause.Text(" ∧ "))
		}
		whole.Parts = append(whole.Parts, a.Parts...)
	}
	if len(whole.Parts) == 0 {
		return clause.Atom{}, fmt.Errorf("the clause is empty")
	}
	return whole, nil
}
