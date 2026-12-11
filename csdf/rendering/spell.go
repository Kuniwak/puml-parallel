package rendering

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// SpellWith writes a clause back through g (core.Spell): each conjunct an
// atom as it is (plainAtom), else the one atom g renders of it, a let
// among them; a diagram recording a language or a marker version other
// than g's is a *Error.
func SpellWith(g Glue) core.Spell {
	return func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
		if err := Recorded(recorded, g); err != nil {
			return clause.And{}, &Error{err}
		}
		return clause.MapConjuncts(f, func(c clause.Formula) (clause.Formula, error) {
			if plainAtom(c) {
				return c, nil
			}
			written, err := WriteClause(g, clause.And{Conjuncts: []clause.Formula{c}}, role)
			if err != nil {
				return nil, &Error{err}
			}
			return written.Conjuncts[0], nil
		})
	}
}

// plainAtom says whether c is an atom g writes as it is: one holding no
// hinted hole, which a let binds (clause.AtomLet).
func plainAtom(c clause.Formula) bool {
	a, ok := c.(clause.Atom)
	if !ok {
		return false
	}
	_, bindings := clause.AtomLet(a)
	return bindings == nil
}
