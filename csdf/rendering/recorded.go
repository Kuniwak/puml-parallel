package rendering

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// LiftRecorded reads the markers of a clause f of role in a diagram
// recording the language recorded by byLanguage. A clause of a diagram
// recording no language is refused with core.ErrClauseWithoutLanguage, as an *Error; a
// diagram of events alone holds none and records no language.
func LiftRecorded(byLanguage core.Lift) core.Lift {
	return func(f clause.And, role core.Role, recorded *core.Language) (core.Lifted, error) {
		if recorded != nil {
			return byLanguage(f, role, recorded)
		}
		if len(f.Conjuncts) > 0 {
			return core.Lifted{}, &Error{Err: core.ErrClauseWithoutLanguage}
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
