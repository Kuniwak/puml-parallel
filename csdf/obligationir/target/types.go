package target

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
)

// DefineTypes is the definer defining the predicate of each type of types
// as holding of exactly its values, each the canonical text of a literal,
// and asking other of every other constant and of the prelude: the types of
// the checks data (docs/GLUE_COMMANDS.md, Checks data and checks code).
func DefineTypes(types map[string][]string, other Definer) Definer {
	return typesDefiner{types: types, other: other}
}

type typesDefiner struct {
	types map[string][]string
	other Definer
}

func (d typesDefiner) Prelude() (string, error) { return d.other.Prelude() }

func (d typesDefiner) Definitions(syms []obligationir.Symbol, name Name) (obligationir.Definitions, error) {
	n, err := notation(name)
	if err != nil {
		return nil, err
	}
	defs := obligationir.Definitions{}
	var rest []obligationir.Symbol
	for _, s := range syms {
		values, ok := d.types[s.Text]
		if s.Kind != obligationir.KindType || !ok {
			rest = append(rest, s)
			continue
		}
		body, err := n.TypeBody("v", values)
		if err != nil {
			return nil, fmt.Errorf("target.DefineTypes: the type %s: %w", s.Text, err)
		}
		defs[s.Name] = obligationir.Definition{Params: []string{"v"}, Text: body}
	}
	others, err := d.other.Definitions(rest, name)
	if err != nil {
		return nil, err
	}
	return others.With(defs), nil
}

// notation is how the prover name spells formulas.
func notation(name Name) (obligationir.Notation, error) {
	switch name {
	case NameIsabelle:
		return isabelle.Notation, nil
	case NameLean:
		return lean.Notation, nil
	}
	return obligationir.Notation{}, fmt.Errorf("target: %q is no prover", name)
}
