package explore

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
)

// Candidate is what the clauses admit at a value prompt of a REPL
// (csdfbmc next): the values of the fields of the event, in its order,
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
	w, err := newWalk(m, checks, side, Options{MaxStates: DefaultMaxStates, Env: env})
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
// the state sid (in the diagram's order) from vars, the values of its
// variables in declaration order, per value of the fields of its event,
// in the order the walk takes them. The ghosts are not read: a REPL does
// not keep them.
func Next(m *Model, checks glue.Checks, side Side, env map[string]bool, sid string, vars []*value.Value, edge int) ([]Candidate, error) {
	names, ok := m.vars[sid]
	if !ok {
		return nil, fmt.Errorf("explore.Next: the diagram has no state %q", sid)
	}
	out := m.out[sid]
	if edge < 0 || edge >= len(out) {
		return nil, fmt.Errorf("explore.Next: state %q has %d outgoing edge(s); no edge %d", sid, len(out), edge)
	}
	if len(vars) != len(names) {
		return nil, fmt.Errorf("explore.Next: state %q has %d variable(s), got %d value(s)", sid, len(names), len(vars))
	}
	w, err := newWalk(m, checks, side, Options{MaxStates: DefaultMaxStates, Env: env})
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
		v, err := value.FromEncoded(data)
		if err != nil {
			return nil, fmt.Errorf("explore.DecodeValues: %s: %w", names[i], err)
		}
		out[i] = memberEncodedAs(checks.Types[m.types[names[i]]].Domain, v)
	}
	return out, nil
}

// memberEncodedAs is the value of d whose encoding reads back as v, or v
// when d lists none.
func memberEncodedAs(d glue.Domain, v *value.Value) *value.Value {
	if d.Values == nil {
		return v
	}
	for _, x := range *d.Values {
		var b strings.Builder
		value.WriteJSON(&b, x)
		if y, err := value.FromEncoded([]byte(b.String())); err == nil && value.Equal(y, v) {
			return x
		}
	}
	return v
}
