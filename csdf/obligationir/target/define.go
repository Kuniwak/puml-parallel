package target

import (
	"fmt"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v11/csdf/obligationir"
)

// definitions are the definitions define gives the constants of the
// environment among syms, for the prover name: each atom, function and
// type is asked once, and one define answers null for stays declared
// (docs/GLUE_CAPABILITIES.md, Proving with atoms). A nil define defines
// nothing.
func definitions(syms []obligationir.Symbol, name Name, define Definer) (obligationir.Definitions, error) {
	defs := obligationir.Definitions{}
	if define == nil {
		return defs, nil
	}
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
			return nil, fmt.Errorf("target.definitions: %w", err)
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
