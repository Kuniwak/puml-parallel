package explore

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Candidate is what the clauses admit at a value prompt of a REPL
// (csdfirbmc next): the values of the fields of the event, in its order,
// and those of the variables of the state the step leads to, in
// declaration order.
type Candidate struct {
	Params []Param
	Values []*value.Value
}

// Param is the value of a field of an event.
type Param struct {
	Name  string
	Value *value.Value
}

// Initial is the values of the start state the start post admits, in the
// order the walk takes them; env gives the functions of the environment
// as Options.Env does.
func Initial(m *Model, checks glue.Checks, side Side, env map[string]bool) ([]Candidate, error) {
	w, err := newUnbounded(m, checks, side, Options{Env: env})
	if err != nil {
		return nil, fmt.Errorf("explore.Initial: %w", err)
	}
	starts, err := w.successorValues(m.initPost, map[string]*value.Value{}, m.init, "the start edge")
	if err != nil {
		return nil, fmt.Errorf("explore.Initial: %w", err)
	}
	out := make([]Candidate, len(starts))
	for i, vs := range starts {
		out[i] = Candidate{Values: vs}
	}
	return out, nil
}

// Next is the values the clauses admit after the edge-th outgoing edge of
// the state sid (in the diagram's order) from values, the values of its
// variables in declaration order as JSON (DecodeValues), per value of the
// fields of its event, in the order the walk takes them. The edge is
// checked before the values, as csdfirbmc next checks them. The ghosts are
// not read and their updates not evaluated: a REPL does not keep them.
func Next(m *Model, checks glue.Checks, side Side, env map[string]bool, sid string, values []json.RawMessage, edge int) ([]Candidate, error) {
	if _, ok := m.vars[sid]; !ok {
		return nil, fmt.Errorf("explore.Next: the diagram has no state %q", sid)
	}
	out := m.out[sid]
	if edge < 0 || edge >= len(out) {
		return nil, fmt.Errorf("explore.Next: state %q has %d outgoing edge(s); no edge %d", sid, len(out), edge)
	}
	vars, err := DecodeValues(m, checks, sid, values)
	if err != nil {
		return nil, fmt.Errorf("explore.Next: %w", err)
	}
	w, err := newUnbounded(m, checks, side, Options{Env: env})
	if err != nil {
		return nil, fmt.Errorf("explore.Next: %w", err)
	}
	e := &m.edges[out[edge]]
	var cs []Candidate
	err = w.steps(sid, vars, e, func(before map[string]*value.Value, afters [][]*value.Value) (bool, error) {
		params := make([]Param, len(e.fields))
		for i, f := range e.fields {
			params[i] = Param{Name: f.Name, Value: before[f.Name]}
		}
		for _, a := range afters {
			cs = append(cs, Candidate{Params: slices.Clone(params), Values: a})
		}
		return true, nil
	})
	if err != nil {
		return nil, fmt.Errorf("explore.Next: %w", err)
	}
	return cs, nil
}

// DecodeValues are the values of the variables of the state sid, given as
// JSON as value.WriteJSON writes them (a runtime state of a REPL), each
// read back as the value of its type TYPES lists with the same encoding,
// so that an array is read as the set it encodes, or, when TYPES does not
// list the type, as value.FromEncoded reads it (csdfbmc.values.decode).
func DecodeValues(m *Model, checks glue.Checks, sid string, values []json.RawMessage) ([]*value.Value, error) {
	names, ok := m.vars[sid]
	if !ok {
		return nil, fmt.Errorf("explore.DecodeValues: the diagram has no state %q", sid)
	}
	if len(values) != len(names) {
		return nil, fmt.Errorf("explore.DecodeValues: state %q has %d variable(s), got %d value(s)", sid, len(names), len(values))
	}
	out := make([]*value.Value, len(values))
	for i, data := range values {
		var members []*value.Value
		if d := checks.Types[m.types[names[i]]].Domain; d.Values != nil {
			members = *d.Values
		}
		v, err := value.DecodeIn(members, data)
		if err != nil {
			return nil, fmt.Errorf("explore.DecodeValues: %s: %w", names[i], err)
		}
		out[i] = v
	}
	return out, nil
}
