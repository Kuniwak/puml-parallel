package explore

import (
	"errors"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
)

// fakeSide is a side process whose answers are functions, telling onAsk what it
// is asked.
type fakeSide struct {
	guard      func(atom clause.AtomWire, vs []*value.Value) bool
	post       func(atom clause.AtomWire, vs []*value.Value) [][]*value.Value
	decide     func(fn string, vs []*value.Value) *bool
	apply      func(fn string, vs []*value.Value) *value.Value
	ghosts     func(event string, env glue.Binding) []*value.Value
	invariants func(env glue.Binding) []string
	symmetric  func(atom clause.AtomWire, params, maps []int) string // nil for a side that does not answer symmetric
	module     func(names, maps []string) string                     // nil for a side that does not answer module_symmetric
	onAsk      func(n int)                                           // told the number of lists of values of each request, when given
}

func each[T any](f *fakeSide, n int, at func(int) T) []T {
	if f.onAsk != nil {
		f.onAsk(n)
	}
	out := make([]T, n)
	for i := range out {
		out[i] = at(i)
	}
	return out
}

func (f *fakeSide) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	return each(f, len(values), func(i int) bool { return f.guard(atom, values[i]) }), nil
}

func (f *fakeSide) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	return each(f, len(values), func(i int) [][]*value.Value { return f.post(atom, values[i]) }), nil
}

func (f *fakeSide) Decide(fn string, values [][]*value.Value) ([]*bool, error) {
	return each(f, len(values), func(i int) *bool { return f.decide(fn, values[i]) }), nil
}

func (f *fakeSide) Apply(fn string, values [][]*value.Value) ([]*value.Value, error) {
	return each(f, len(values), func(i int) *value.Value { return f.apply(fn, values[i]) }), nil
}

func (f *fakeSide) Ghosts(event string, envs []glue.Binding) ([][]*value.Value, error) {
	return each(f, len(envs), func(i int) []*value.Value { return f.ghosts(event, envs[i]) }), nil
}

func (f *fakeSide) Invariants(envs []glue.Binding) ([][]string, error) {
	return each(f, len(envs), func(i int) []string { return f.invariants(envs[i]) }), nil
}

func (f *fakeSide) Symmetric(atom clause.AtomWire, params, maps []int, groups [][]string) (string, error) {
	if f.symmetric == nil {
		return "", errors.New("the fake side does not answer symmetric")
	}
	return f.symmetric(atom, params, maps), nil
}

func (f *fakeSide) ModuleSymmetric(names, maps []string, groups [][]string) (string, error) {
	if f.module == nil {
		return "", errors.New("the fake side does not answer module_symmetric")
	}
	return f.module(names, maps), nil
}
