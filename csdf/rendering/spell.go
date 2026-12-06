package rendering

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// SpellWith writes a clause back through g (core.Spell): each conjunct an
// atom as it is, else the one atom g renders of it; a diagram recording a
// language or a marker version other than g's is a *Error.
func SpellWith(g Glue) core.Spell {
	return func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
		if err := Recorded(recorded, g); err != nil {
			return clause.And{}, &Error{err}
		}
		var out clause.And
		for _, c := range clause.Flat(f) {
			if _, ok := c.(clause.Atom); !ok {
				written, err := WriteClause(g, clause.And{Conjuncts: []clause.Formula{c}}, role)
				if err != nil {
					return clause.And{}, &Error{err}
				}
				c = written.Conjuncts[0]
			}
			out.Conjuncts = append(out.Conjuncts, c)
		}
		return out, nil
	}
}
