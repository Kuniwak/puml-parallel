// Package representation reads the representations of a diagram
// (docs/REPRESENTATIONS.md) through the glues of their languages.
package representation

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Glues are the glues the representations of a diagram are read through,
// by the language each reads.
type Glues map[string]rendering.Glue

var _ csdf.ConjunctCounter = Glues{}

// Reads refuses a representation recording no language, and one whose
// language no glue of gs reads: no glue is there to split its clauses.
func (gs Glues) Reads(representation string, language *csdf.LanguageSyntax) error {
	_, err := gs.of(representation, language)
	return err
}

// Count is how many conjuncts the glue of the language the representation
// records reads c as (rendering.Conjuncts).
func (gs Glues) Count(representation string, language *csdf.LanguageSyntax, c *csdf.ClauseSyntax, role core.Role) (int, error) {
	g, err := gs.of(representation, language)
	if err != nil {
		return 0, err
	}
	f, err := clause.FormulaOf(c.Syntax)
	if err != nil {
		return 0, err
	}
	return rendering.Conjuncts(g, f, role, core.Language{Name: language.Name, Version: language.Version})
}

func (gs Glues) of(representation string, language *csdf.LanguageSyntax) (rendering.Glue, error) {
	if language == nil {
		return nil, fmt.Errorf("the representation %s records no language, so no glue splits its clauses into conjuncts: record ' CSDF-LANGUAGE %s NAME VERSION", representation, representation)
	}
	g, ok := gs[language.Name]
	if !ok {
		return nil, fmt.Errorf("no glue given reads the language %s of the representation %s", language.Name, representation)
	}
	return g, nil
}
