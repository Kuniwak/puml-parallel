package lifttest

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// OnePost is a diagram recording no language whose one clause is the start
// edge's post of one conjunct.
const OnePost = "@startuml\nstate \"a\" as a\na : x ; Nat\n[*] --> a : $x' is zero\n' CSDF-POST-MODE predicate\n@enduml\n"

// ShowingAs is a lift reading each clause as it is and showing each of its
// conjuncts as the atom text, as a glue writing them so would.
func ShowingAs(text string) core.Lift {
	return func(f clause.And, _ core.Role, _ *core.Language) (core.Lifted, error) {
		out := core.Lifted{Clause: f}
		for _, c := range clause.Flat(f) {
			out.Conjuncts = append(out.Conjuncts, core.Conjunct{Read: clause.And{Conjuncts: []clause.Formula{c}}, Shown: atom(text)})
		}
		return out, nil
	}
}

// SpellingAs is a spell writing every clause back as the atom text.
func SpellingAs(text string) core.Spell {
	return func(clause.And, core.Role, *core.Language) (clause.And, error) { return atom(text), nil }
}

// atom is the clause of the one atom text.
func atom(text string) clause.And {
	return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text(text)}}}}
}
