// Package representation reads the representations of a diagram
// (docs/REPRESENTATIONS.md) through the glues of their languages.
package representation

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Glue is a glue a representation is read through: its rendering, and
// Reads, the marker versions it lifts.
type Glue interface {
	rendering.Glue
	Reads() []string
}

// Glues are the glues the representations of a diagram are read through,
// by the language each reads.
type Glues map[string]Glue

// Of is the glue of the language the representation named records,
// refusing one recording no language or one no glue of gs reads.
func (gs Glues) Of(representation string, language *csdf.LanguageSyntax) (Glue, error) {
	if language == nil {
		return nil, fmt.Errorf("the representation %s records no language, so no glue reads its clauses: record ' CSDF-LANGUAGE %s NAME VERSION", representation, representation)
	}
	g, ok := gs[language.Name]
	if !ok {
		return nil, fmt.Errorf("no glue given reads the language %s of the representation %s", language.Name, representation)
	}
	return g, nil
}
