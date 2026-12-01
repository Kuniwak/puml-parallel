package inprocess

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
)

// Query is what a REPL asks at a value prompt (csdfbmc next): with
// Initial, the values of the start state; else the values after the
// Edge-th outgoing edge of the state State whose variables hold Values,
// JSON as value.WriteJSON writes them, in declaration order. Env gives the
// functions of the environment as explore.Options.Env does.
type Query struct {
	Initial bool
	State   string
	Values  []json.RawMessage
	Edge    int
	Env     map[string]bool
}

// Candidates answers q of diagram, as csdfpromote -format json prints it,
// with the side atoms and module answer by, in this process.
func Candidates(diagram []byte, atoms Atoms, module checks.Module, q Query) ([]explore.Candidate, error) {
	m, err := explore.Load(diagram)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Candidates: %w", err)
	}
	c, err := module.Glue()
	if err != nil {
		return nil, fmt.Errorf("inprocess.Candidates: the checks module: %w", err)
	}
	side := explore.Cached(New(atoms, module))
	var cs []explore.Candidate
	if q.Initial {
		cs, err = explore.Initial(m, c, side, q.Env)
	} else {
		vars, derr := explore.DecodeValues(m, c, q.State, q.Values)
		if derr != nil {
			return nil, fmt.Errorf("inprocess.Candidates: %w", derr)
		}
		cs, err = explore.Next(m, c, side, q.Env, q.State, vars, q.Edge)
	}
	if err != nil {
		return nil, fmt.Errorf("inprocess.Candidates: %w", err)
	}
	return cs, nil
}
