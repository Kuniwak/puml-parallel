package rendering

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// LiftRecorded reads the markers of a clause f of role in a diagram
// recording the language recorded by byLanguage. A diagram recording no
// language holds no marker and is read as written; an atom shaped as a
// marker there, its text holding csdfbuiltin., is refused, for its
// language is not recorded.
func LiftRecorded(byLanguage core.Lift) core.Lift {
	return func(f clause.And, role core.Role, recorded *core.Language) (core.Lifted, error) {
		if recorded != nil {
			return byLanguage(f, role, recorded)
		}
		if markerShaped(f) {
			return core.Lifted{}, fmt.Errorf("the clause holds a marker of a glue, %s…, but the diagram records no language: write the line ' CSDF-LANGUAGE NAME VERSION of the glue (docs/NO_BUILTIN_SYNTAX.md)", markerPrefix)
		}
		return core.LiftedAsWritten(f), nil
	}
}

// SpellRecorded writes a clause f of role, lifted from a diagram recording
// the language recorded, back as LiftRecorded read it (core.Spell): by
// byLanguage, and a diagram recording no language's as it is, a conjunct
// at a time.
func SpellRecorded(byLanguage core.Spell) core.Spell {
	return func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
		if recorded == nil {
			return core.AsWritten(f, role, recorded)
		}
		return byLanguage(f, role, recorded)
	}
}

// markerPrefix starts the markers of every glue: the name of its marker
// package.
const markerPrefix = "csdfbuiltin."

// markerShaped says whether an atom of f holds markerPrefix in its text.
func markerShaped(f clause.And) bool {
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case clause.And:
			if markerShaped(c) {
				return true
			}
		case clause.Atom:
			for _, p := range c.Parts {
				if t, ok := p.(clause.Text); ok && strings.Contains(string(t), markerPrefix) {
					return true
				}
			}
		}
	}
	return false
}
