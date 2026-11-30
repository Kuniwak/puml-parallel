package explore

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v9/csdf/glue"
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
}

// asked is the meaning of the atoms a Side gives: the environment decides
// the functions environment declares, each as ENVIRONMENT gives it or, when
// it gives nothing, as env does (Options.Env); the glue reads every other atom. carrier
// gives the values of a type. The side is asked once per list of values,
// which a pure atom allows.
type asked struct {
	side        Side
	environment map[string]glue.Given
	env         map[string]bool
	carrier     func(typ string) ([]*value.Value, error)
	guards      memo[bool]
	posts       memo[[][]*value.Value]
	decided     memo[bool]
	applied     memo[*value.Value]
}

func newAsked(side Side, environment map[string]glue.Given, env map[string]bool, carrier func(string) ([]*value.Value, error)) *asked {
	return &asked{side: side, environment: environment, env: env, carrier: carrier}
}

func (m *asked) ofEnvironment(a *atom) bool {
	_, ok := m.environment[a.function]
	return ok
}

func (m *asked) decide(fn string, args []*value.Value) (bool, error) {
	g := m.environment[fn]
	switch {
	case g.Truth != nil:
		return *g.Truth, nil
	case g.Function:
		return m.decided.of(fn, args, func() (bool, error) {
			got, err := m.side.Decide(fn, [][]*value.Value{args})
			if err != nil {
				return false, err
			}
			if got[0] == nil {
				return false, fmt.Errorf("the environment decides nothing for %q", fn)
			}
			return *got[0], nil
		})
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
	return m.guards.of(atomKey(a), args, func() (bool, error) {
		got, err := m.side.Guard(a.wire, [][]*value.Value{args})
		if err != nil {
			return false, err
		}
		return got[0], nil
	})
}

func (m *asked) post(a *atom, before []*value.Value, types []string) ([][]*value.Value, error) {
	if !m.ofEnvironment(a) {
		return m.posts.of(atomKey(a), before, func() ([][]*value.Value, error) {
			got, err := m.side.Post(a.wire, [][]*value.Value{before})
			if err != nil {
				return nil, err
			}
			return got[0], nil
		})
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
			after = append(after, args[i])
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
	return m.applied.of(fn, args, func() (*value.Value, error) {
		got, err := m.side.Apply(fn, [][]*value.Value{args})
		if err != nil {
			return nil, err
		}
		return got[0], nil
	})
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

func atomKey(a *atom) string { return fmt.Sprintf("#%d", a.id) }

// memo keeps what was answered of a name and a list of values.
type memo[T any] struct {
	kept map[uint64][]memoEntry[T]
}

type memoEntry[T any] struct {
	name string
	args []*value.Value
	got  T
}

// of is what was answered of name and args, or what answer gives, kept.
func (m *memo[T]) of(name string, args []*value.Value, answer func() (T, error)) (T, error) {
	h := value.HashOf(args...) ^ value.String(name).Hash()
	for _, e := range m.kept[h] {
		if e.name == name && slices.EqualFunc(e.args, args, value.Equal) {
			return e.got, nil
		}
	}
	got, err := answer()
	if err != nil {
		return got, err
	}
	if m.kept == nil {
		m.kept = map[uint64][]memoEntry[T]{}
	}
	m.kept[h] = append(m.kept[h], memoEntry[T]{name: name, args: slices.Clone(args), got: got})
	return got, nil
}
