package target

import (
	"fmt"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v12/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v12/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v12/csdf/obligationir"
)

// AskEach is the definer that asks define, with the define request, of
// each atom, function and type of the environment once; one define answers
// null for stays declared (docs/GLUE_CAPABILITIES.md, Proving with atoms).
type AskEach func(glue.DefineRequest) (*string, error)

// Definitions are the definitions define gives the constants among syms.
func (define AskEach) Definitions(syms []obligationir.Symbol, name Name) (obligationir.Definitions, error) {
	defs := obligationir.Definitions{}
	for _, s := range syms {
		if !obligationir.Uninterpreted(s) {
			continue
		}
		r, err := defineRequest(s, name)
		if err != nil {
			return nil, err
		}
		text, err := define(r)
		if err != nil {
			return nil, fmt.Errorf("target.AskEach.Definitions: %w", err)
		}
		if text != nil {
			defs[s.Name] = obligationir.Definition{Params: r.Params, Text: *text}
		}
	}
	return defs, nil
}

// defineRequest is the define request of the constant s for the prover
// name, its parameters p1 to pn.
func defineRequest(s obligationir.Symbol, name Name) (glue.DefineRequest, error) {
	params := make([]string, s.Arity)
	for i := range params {
		params[i] = "p" + strconv.Itoa(i+1)
	}
	r := glue.DefineRequest{Target: string(name), Name: s.Name, Params: params}
	switch s.Kind {
	case obligationir.KindAtom:
		if s.MixedPrimed {
			return glue.DefineRequest{}, fmt.Errorf("target.defineRequest: the atom %s is read with an argument after the step in one clause and before it in another, which one define request cannot say; write the two with different texts", s.Text)
		}
		text, holes, err := clause.FunctionPieces(s.Text)
		if err != nil {
			return glue.DefineRequest{}, fmt.Errorf("target.defineRequest: %w", err)
		}
		r.Atom = &clause.AtomWire{Text: text, Holes: holes, Primed: s.Primed}
	case obligationir.KindFunction:
		r.Function = s.Text
	case obligationir.KindType:
		r.Type = s.Text
	}
	return r, nil
}
