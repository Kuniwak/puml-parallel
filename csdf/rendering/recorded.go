package rendering

import (
	"errors"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// LiftRecorded reads the markers of a clause f of role in a diagram
// recording the language recorded by byLanguage. A clause of a diagram
// recording no language is refused with ErrNoLanguage, as an *Error; a
// diagram of events alone holds none and records no language.
func LiftRecorded(byLanguage core.Lift) core.Lift {
	return func(f clause.And, role core.Role, recorded *core.Language) (core.Lifted, error) {
		if recorded != nil {
			return byLanguage(f, role, recorded)
		}
		if len(f.Conjuncts) > 0 {
			return core.Lifted{}, &Error{Err: ErrNoLanguage}
		}
		return core.LiftedAsWritten(f), nil
	}
}

// ErrNoLanguage refuses a clause of a diagram recording no language: every
// diagram a glue reads records its glue's (docs/NO_BUILTIN_SYNTAX.md, The
// language of a CSDF).
var ErrNoLanguage = errors.New("the diagram holds a clause but records no language: record it by csdflint -rewrite -evaluator LANG=CMD, which writes the line ' CSDF-LANGUAGE NAME VERSION of the glue (docs/NO_BUILTIN_SYNTAX.md)")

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

// MarkerPrefix starts the markers of every glue: the name of its marker
// package.
const MarkerPrefix = "csdfbuiltin."

// MarkerShaped says whether an atom of f holds MarkerPrefix in its text.
func MarkerShaped(f clause.And) bool {
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case clause.And:
			if MarkerShaped(c) {
				return true
			}
		case clause.Atom:
			for _, p := range c.Parts {
				if t, ok := p.(clause.Text); ok && strings.Contains(string(t), MarkerPrefix) {
					return true
				}
			}
		}
	}
	return false
}
