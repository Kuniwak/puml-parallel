package explore

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Side is the side process the walk asks, through the evaluator protocol
// (csdfbmc/protocol.py), about the atoms and the checks module, but for
// the checks request, which the caller asks before the walk; a
// glue.Client started on csdfbmc.serve --checks is one.
type Side interface {
	Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error)
	Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error)
	Decide(function string, values [][]*value.Value) ([]*bool, error)
	Apply(function string, values [][]*value.Value) ([]*value.Value, error)
	Ghosts(event string, envs []glue.Binding) ([][]*value.Value, error)
	Invariants(envs []glue.Binding) ([][]string, error)
	// Inputs gives, per list of values of the state before the step, the
	// valuations the input function returns of the fields it gives
	// (docs/NEXT_STATE_FUNCTIONS.md, Input functions).
	Inputs(function string, values [][]*value.Value) ([][][]*value.Value, error)
}

// asked is the meaning of the atoms a Side gives: the environment decides
// the functions environment declares, each as ENVIRONMENT gives it or, when
// it gives nothing, as env does (Options.Env); the glue reads every other
// atom. carrier gives the values of a type, and seen what a clause sees of
// an instance at each local state: each value is asked about as a glue sees
// it (visible). Each question goes to the side; Cached keeps what it
// answered.
type asked struct {
	side        Side
	environment map[string]glue.Given
	env         map[string]bool
	carrier     func(typ string) ([]*value.Value, error)
	seen        map[string]value.Seen
}

func newAsked(side Side, environment map[string]glue.Given, env map[string]bool, carrier func(string) ([]*value.Value, error), seen map[string]value.Seen) *asked {
	return &asked{side: side, environment: environment, env: env, carrier: carrier, seen: seen}
}

func (m *asked) visible(vs []*value.Value) []*value.Value {
	out := make([]*value.Value, len(vs))
	for i, v := range vs {
		out[i] = value.Visible(v, m.seen)
	}
	return out
}

func (m *asked) ofEnvironment(a *atom) bool {
	_, ok := m.environment[a.function]
	return ok
}

func (m *asked) decide(fn string, args []*value.Value) (bool, error) {
	args = m.visible(args)
	g := m.environment[fn]
	switch {
	case g.Truth != nil:
		return *g.Truth, nil
	case g.Function:
		got, err := m.side.Decide(fn, [][]*value.Value{args})
		if err != nil {
			return false, err
		}
		if got[0] == nil {
			return false, fmt.Errorf("the environment decides nothing for %q", fn)
		}
		return *got[0], nil
	}
	if b, ok := m.env[fn]; ok {
		return b, nil
	}
	return false, fmt.Errorf("internal error: nothing decides %q, which the walk checked before it started", fn)
}

func (m *asked) guard(a *atom, args []*value.Value) (bool, error) {
	if m.ofEnvironment(a) {
		return m.decide(a.function, args)
	}
	for i, v := range args {
		args[i] = value.Visible(v, m.seen)
	}
	var got []bool
	var err error
	if n, ok := m.side.(named); ok {
		if holds, kept := n.guardKept(a.name, args); kept {
			return holds, nil
		}
		got, err = n.guardNamed(a.name, a.wire, [][]*value.Value{slices.Clone(args)})
	} else {
		got, err = m.side.Guard(a.wire, [][]*value.Value{slices.Clone(args)})
	}
	if err != nil {
		return false, err
	}
	return got[0], nil
}

func (m *asked) post(a *atom, before []*value.Value, types []string) ([][]*value.Value, error) {
	if !m.ofEnvironment(a) {
		seen := m.visible(before)
		var got [][][]*value.Value
		var err error
		if n, ok := m.side.(named); ok {
			if afters, kept := n.postKept(a.name, seen); kept {
				return afters, nil
			}
			got, err = n.postNamed(a.name, a.wire, [][]*value.Value{seen})
		} else {
			got, err = m.side.Post(a.wire, [][]*value.Value{seen})
		}
		if err != nil {
			return nil, err
		}
		return got[0], nil
	}
	carriers := make([][]*value.Value, len(types))
	for i, t := range types {
		vs, err := m.carrier(t)
		if err != nil {
			return nil, err
		}
		carriers[i] = vs
	}
	var out [][]*value.Value
	for after := range product(carriers) {
		ok, err := m.decide(a.function, merged(a, before, after))
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, slices.Clone(after))
		}
	}
	return out, nil
}

func (m *asked) postHolds(a *atom, args []*value.Value) (bool, error) {
	if m.ofEnvironment(a) {
		return m.decide(a.function, args)
	}
	var before, after []*value.Value
	for i, p := range a.wire.Primed {
		if p {
			after = append(after, value.ForgetViews(value.Visible(args[i], m.seen)))
		} else {
			before = append(before, args[i])
		}
	}
	afters, err := m.post(a, before, nil)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(afters, func(t []*value.Value) bool { return slices.EqualFunc(t, after, value.Equal) }), nil
}

func (m *asked) apply(fn string, args []*value.Value) (*value.Value, error) {
	got, err := m.side.Apply(fn, [][]*value.Value{m.visible(args)})
	if err != nil {
		return nil, err
	}
	return got[0], nil
}

// inputs are the valuations the input function fn returns of ins, the
// values of its inputs, each the values of the fields it gives, as the
// walk holds them (csdfbmc/meaning.py, AtomMeaning.inputs).
func (m *asked) inputs(fn string, ins []*value.Value) ([][]*value.Value, error) {
	seen := m.visible(ins)
	var valuations [][]*value.Value
	kept := false
	if n, ok := m.side.(named); ok {
		valuations, kept = n.inputsKept(fn, seen)
	}
	if !kept {
		got, err := m.side.Inputs(fn, [][]*value.Value{seen})
		if err != nil {
			return nil, err
		}
		valuations = got[0]
	}
	out := make([][]*value.Value, len(valuations))
	for i, valuation := range valuations {
		out[i] = make([]*value.Value, len(valuation))
		for j, v := range valuation {
			out[i][j] = value.ForgetViews(v)
		}
	}
	return out, nil
}

// merged is the values of all the arguments of a, from those before the
// step and those after it, each in order.
func merged(a *atom, before, after []*value.Value) []*value.Value {
	out := make([]*value.Value, 0, len(a.wire.Primed))
	b, f := 0, 0
	for _, p := range a.wire.Primed {
		if p {
			out = append(out, after[f])
			f++
		} else {
			out = append(out, before[b])
			b++
		}
	}
	return out
}
