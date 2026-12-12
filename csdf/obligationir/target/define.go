package target

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
)

// Ask is the definer that asks a proof glue: Define, with the define
// request, of each atom, function and type of the environment once; one
// Define answers null for stays declared (docs/glues/capabilities.md,
// Proving with atoms); and AskDefs once for the files of DEFS
// (docs/GLUE_PROTOCOL.md, Proof definitions). Both are required.
type Ask struct {
	Define  func(protocol.DefineRequest) (*string, error)
	AskDefs func() (map[string]string, error)
}

// NoDefs is the AskDefs of a definer giving no DEFS.
func NoDefs() (map[string]string, error) { return map[string]string{}, nil }

// Defs are what a.AskDefs gives; an Ask without it is an error.
func (a Ask) Defs() (map[string]string, error) {
	if a.AskDefs == nil {
		return nil, errors.New("target.Ask.Defs: the Ask asks for no DEFS; every Ask needs AskDefs, NoDefs for none")
	}
	return a.AskDefs()
}

// Definitions are the definitions a.Define gives the constants among syms.
func (a Ask) Definitions(syms []obligationir.Symbol, name Name) (obligationir.Definitions, error) {
	defs := obligationir.Definitions{}
	for _, s := range syms {
		if !obligationir.Uninterpreted(s) {
			continue
		}
		r, err := defineRequest(s, name)
		if err != nil {
			return nil, err
		}
		text, err := a.Define(r)
		if err != nil {
			return nil, fmt.Errorf("target.Ask.Definitions: %w", err)
		}
		if text != nil {
			defs[s.Name] = obligationir.Definition{Params: r.Params, Text: *text}
		}
	}
	return defs, nil
}

// defineRequest is the define request of the constant s for the prover
// name, its parameters p1 to pn.
func defineRequest(s obligationir.Symbol, name Name) (protocol.DefineRequest, error) {
	params := make([]string, s.Arity)
	for i := range params {
		params[i] = "p" + strconv.Itoa(i+1)
	}
	r := protocol.DefineRequest{Target: string(name), Name: s.Name, Params: params}
	switch s.Kind {
	case obligationir.KindAtom:
		if s.MixedPrimed {
			return protocol.DefineRequest{}, fmt.Errorf("target.defineRequest: the atom %s is read with an argument after the step in one clause and before it in another, which one define request cannot say; write the two with different texts", s.Text)
		}
		text, holes, err := clause.FunctionPieces(s.Text)
		if err != nil {
			return protocol.DefineRequest{}, fmt.Errorf("target.defineRequest: %w", err)
		}
		r.Atom = &clause.AtomWire{Text: text, Holes: holes, Primed: s.Primed}
	case obligationir.KindFunction:
		r.Function = s.Text
	case obligationir.KindType:
		r.Type = s.Text
	}
	return r, nil
}
