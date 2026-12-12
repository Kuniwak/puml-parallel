package golang

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
)

// goLift reads the Go glue's markers of the examples, which record go.
var goLift = markers.LiftRecorded(core.LiftReading(func(clause.And, core.Role, *core.Language) (clause.And, error) {
	return clause.And{}, errors.New("an example records a language other than go")
}))

// goSpell writes a clause as the glue of its diagram spells it: the Go
// glue's by its table, in-process, and a clause of another language's
// twin, whose glue writes an atom holding no hinted hole as it is, as it
// is (spellPlain).
var goSpell = markers.SpellRecorded(spellPlain)

// spellPlain writes f, of a diagram recording a language with no glue in
// the process, as every glue writes an atom holding no hinted hole: as it
// is. Any other conjunct only the language's own glue writes, and is
// refused.
func spellPlain(f clause.And, _ core.Role, recorded *core.Language) (clause.And, error) {
	for _, c := range f.Conjuncts {
		a, ok := c.(clause.Atom)
		if !ok {
			return clause.And{}, fmt.Errorf("no glue of %s in the test writes the conjunct %T", recorded.Name, c)
		}
		if _, bindings := clause.AtomLet(a); bindings != nil {
			return clause.And{}, fmt.Errorf("no glue of %s in the test writes an atom holding a hinted hole", recorded.Name)
		}
	}
	return f, nil
}
