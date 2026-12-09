package inprocess

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
)

// Query is what a REPL asks at a value prompt (csdfirbmc next): with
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
func Candidates(source io.Reader, atoms Atoms, module checks.Module, q Query) ([]explore.Candidate, error) {
	diagram, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Candidates: %w", err)
	}
	m, err := load(diagram)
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
		cs, err = explore.Next(m, c, side, q.Env, q.State, q.Values, q.Edge)
	}
	if err != nil {
		return nil, fmt.Errorf("inprocess.Candidates: %w", err)
	}
	return cs, nil
}

// ParseRuntimeState is the state and the values, in declaration order, of
// data, a runtime state as csdfrepl prints it: {"state_id": ..., "values":
// [{"name": ..., "value": ...}, ...]}.
func ParseRuntimeState(source io.Reader) (string, []json.RawMessage, error) {
	data, err := io.ReadAll(source)
	if err != nil {
		return "", nil, fmt.Errorf("inprocess.ParseRuntimeState: %w", err)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return "", nil, errors.New("inprocess.ParseRuntimeState: give a runtime state object with state_id and values")
	}
	var s struct {
		StateID string `json:"state_id"`
		Values  []struct {
			Value json.RawMessage `json:"value"`
		} `json:"values"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return "", nil, fmt.Errorf("inprocess.ParseRuntimeState: %w", err)
	}
	values := make([]json.RawMessage, len(s.Values))
	for i, v := range s.Values {
		values[i] = v.Value
	}
	return s.StateID, values, nil
}
