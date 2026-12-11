// Package guard is the guard driver's library: the values of the leaves of
// the guards of the edges out of a state of a model, taken or not, of the
// model's leaves (model.Leaves), by which the bounded model checker and
// csdfircover judge the guard criterion (#552). A trace records events
// alone; the leaves are the model's to give.
package guard

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// ErrNoLeaves is the error of a model that gives no leaves of its guards
// (model.Labels.Leaves nil).
var ErrNoLeaves = errors.New("the model gives no values of the leaves of its guards")

// Leaves are the values of the leaves of the guard of the edge of index
// Edge out of a state, of an event receiving Received, a value per
// received field in order: per conjunct, a value per leaf, nil of a leaf
// the guard does not evaluate (model.Leaves).
type Leaves struct {
	Edge     int
	Received []*value.Value
	Values   [][]*bool
}

// Taken are the leaves of the guard of the edge the pair l takes out of
// s, of the values l's event receives; ok is false of ✓, which has no
// guard. A model giving no leaves is ErrNoLeaves.
func Taken(ctx context.Context, m model.Model, s model.State, l model.Labelled) (out Leaves, ok bool, err error) {
	leaves := m.Leaves()
	if leaves == nil {
		return Leaves{}, false, fmt.Errorf("guard.Taken: %w", ErrNoLeaves)
	}
	if l.Edge < 0 {
		return Leaves{}, false, nil
	}
	received := receivedOf(m.Edges()[l.Edge], l.Values)
	values, err := leaves(ctx, s, l.Edge, received)
	if err != nil {
		return Leaves{}, false, fmt.Errorf("guard.Taken: %w", err)
	}
	return Leaves{Edge: l.Edge, Received: received, Values: values}, true, nil
}

// Out are the leaves of the guard of each edge out of s, in the order of
// the edges, once per tuple of the values its event may receive, of the
// model's inputs of its channel (model.Core.Inputs); once of an edge
// receiving nothing. An edge whose inputs the model cannot enumerate
// (model.ErrUnbounded) gives none. A model giving no leaves is
// ErrNoLeaves.
func Out(ctx context.Context, m model.Model, s model.State) ([]Leaves, error) {
	leaves := m.Leaves()
	if leaves == nil {
		return nil, fmt.Errorf("guard.Out: %w", ErrNoLeaves)
	}
	var out []Leaves
	for i, e := range m.Edges() {
		if e.Src != s.Control {
			continue
		}
		tuples, err := tuplesOf(ctx, m, s, e)
		if errors.Is(err, model.ErrUnbounded) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("guard.Out: the inputs of the edge %d: %w", i, err)
		}
		for _, received := range tuples {
			values, err := leaves(ctx, s, i, received)
			if err != nil {
				return nil, fmt.Errorf("guard.Out: %w", err)
			}
			out = append(out, Leaves{Edge: i, Received: received, Values: values})
		}
	}
	return out, nil
}

// tuplesOf are the tuples of the values the event of e may receive at s:
// the one empty tuple of an event receiving nothing.
func tuplesOf(ctx context.Context, m model.Model, s model.State, e model.Edge) ([][]*value.Value, error) {
	if !slices.ContainsFunc(e.Fields, func(f model.Field) bool { return !f.Send }) {
		return [][]*value.Value{{}}, nil
	}
	return m.Inputs(ctx, s, e.Channel)
}

// receivedOf are the values of fields of the fields e receives, in order.
func receivedOf(e model.Edge, fields []*value.Value) []*value.Value {
	out := []*value.Value{}
	for i, f := range e.Fields {
		if !f.Send {
			out = append(out, fields[i])
		}
	}
	return out
}
