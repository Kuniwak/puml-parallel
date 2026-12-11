package checks

import (
	"bytes"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Function is a function of the DEFS the checks data names: the names of
// its parameters, which are the names it reads, and its body, Value for a
// function of a value, Truth for a function of a truth value or Domain for
// the function of no parameter giving the values of a type, one of the
// three.
type Function struct {
	Params []string
	Value  func(args ...*value.Value) *value.Value
	Truth  func(args ...*value.Value) bool
	Domain func() Domain
}

// Functions are the functions of the DEFS by name.
type Functions map[string]Function

// ModuleOf is the checks module of the checks data raw (ReadData), each
// FUNCTION it names the function of fs (Data.Module).
func ModuleOf(source io.Reader, fs Functions) (Module, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return Module{}, fmt.Errorf("checks.ModuleOf: %w", err)
	}
	d, err := ReadData(bytes.NewReader(raw))
	if err != nil {
		return Module{}, err
	}
	return d.Module(fs)
}

// Module is the checks module d gives, each FUNCTION it names the function
// of fs: a type's of its values, a ghost's initial one, an update and an
// application of a value, an invariant and a decision of a truth value;
// each reads the names of its parameters, a type's and an initial value's
// none.
func (d *Data) Module(fs Functions) (Module, error) {
	p, err := d.plan(fs)
	if err != nil {
		return Module{}, err
	}
	m := Module{Types: map[string]Domain{}, Symmetric: d.Symmetric, Environment: map[string]Given{}}
	for _, t := range p.types {
		m.Types[t.key] = t.f.Domain()
	}
	for _, g := range p.ghosts {
		ghost := Ghost{Name: g.name, Initial: g.initial.f.Value(), Updates: map[string]Update{}}
		for _, u := range g.updates {
			f := u.f
			ghost.Updates[u.key] = Update{Reads: f.Params, Fn: func(b protocol.Binding) *value.Value { return f.Value(bound(b, f.Params)...) }}
		}
		m.Ghosts = append(m.Ghosts, ghost)
	}
	for _, inv := range p.invariants {
		f := inv.f
		m.Invariants = append(m.Invariants, Invariant{Name: inv.key, Reads: f.Params, Holds: func(b protocol.Binding) bool { return f.Truth(bound(b, f.Params)...) }})
	}
	for _, e := range p.environment {
		switch {
		case e.truth != nil:
			m.Environment[e.key] = Truth(*e.truth)
		case e.f.Truth != nil:
			m.Environment[e.key] = Decide(e.f.Truth)
		default:
			m.Environment[e.key] = Apply(e.f.Value)
		}
	}
	return m, m.Check()
}

// plan is the checks module d gives before its functions are bound: its
// types (sorted), its ghosts, their initial values and their updates (each
// ghost's events sorted), its invariants and its environment (sorted),
// each FUNCTION resolved of fs and checked to give what is wanted of it.
// Module builds of it at run time and WriteModule writes of it as code, so
// the two cannot differ.
type plan struct {
	types       []planned
	ghosts      []plannedGhost
	invariants  []planned
	environment []planned
}

type plannedGhost struct {
	name    string
	initial planned
	updates []planned
}

// planned is an entry of a plan: its key (an event, an invariant, a
// function of the environment), the FUNCTION's name and its Function, its
// Params never nil; and an environment's truth value, which names none.
type planned struct {
	key, name string
	f         Function
	truth     *bool
}

func (d *Data) plan(fs Functions) (plan, error) {
	var p plan
	for _, t := range sortedKeys(d.Types) {
		f, err := fs.domain(d.Types[t], "the type "+t)
		if err != nil {
			return plan{}, err
		}
		p.types = append(p.types, planned{key: t, name: d.Types[t], f: f})
	}
	for _, g := range d.Ghosts {
		f, err := fs.constant(g.Initial, "the initial value of the ghost "+g.Name)
		if err != nil {
			return plan{}, err
		}
		ghost := plannedGhost{name: g.Name, initial: planned{key: g.Name, name: g.Initial, f: f}}
		for _, ev := range sortedKeys(g.Updates) {
			f, err := fs.valued(g.Updates[ev], fmt.Sprintf("the update of the ghost %s on %s", g.Name, ev))
			if err != nil {
				return plan{}, err
			}
			ghost.updates = append(ghost.updates, planned{key: ev, name: g.Updates[ev], f: f})
		}
		p.ghosts = append(p.ghosts, ghost)
	}
	for _, inv := range d.Invariants {
		f, err := fs.truth(inv.Holds, "the invariant "+inv.Name)
		if err != nil {
			return plan{}, err
		}
		p.invariants = append(p.invariants, planned{key: inv.Name, name: inv.Holds, f: f})
	}
	for _, name := range sortedKeys(d.Environment) {
		given := d.Environment[name]
		what := "the function of the environment " + name
		e := planned{key: name, truth: given.Truth}
		var err error
		switch {
		case given.Decide != "":
			e.name = given.Decide
			e.f, err = fs.truth(given.Decide, what)
		case given.Apply != "":
			e.name = given.Apply
			e.f, err = fs.valued(given.Apply, what)
		}
		if err != nil {
			return plan{}, err
		}
		p.environment = append(p.environment, e)
	}
	return p, nil
}

// bound are the values b gives names, in order.
func bound(b protocol.Binding, names []string) []*value.Value {
	args := make([]*value.Value, len(names))
	for i, n := range names {
		args[i] = b[n]
	}
	return args
}

func (fs Functions) named(name, what string) (Function, error) {
	f, ok := fs[name]
	if !ok {
		return Function{}, fmt.Errorf("the checks data names the function %s for %s, and the DEFS do not define it", name, what)
	}
	if f.Params == nil {
		f.Params = []string{}
	}
	return f, nil
}

func (fs Functions) domain(name, what string) (Function, error) {
	f, err := fs.named(name, what)
	if err == nil && (f.Domain == nil || len(f.Params) > 0) {
		err = fmt.Errorf("the checks data names the function %s for %s, the values of a type, and %s gives no checks.Domain of no parameter", name, what, name)
	}
	return f, err
}

// constant is the function name of fs giving a value of no parameter.
func (fs Functions) constant(name, what string) (Function, error) {
	f, err := fs.named(name, what)
	if err == nil && (f.Value == nil || len(f.Params) > 0) {
		err = fmt.Errorf("the checks data names the function %s for %s, and %s gives no value of no parameter", name, what, name)
	}
	return f, err
}

func (fs Functions) valued(name, what string) (Function, error) {
	f, err := fs.named(name, what)
	if err == nil && f.Value == nil {
		err = fmt.Errorf("the checks data names the function %s for %s, a value, and %s gives another", name, what, name)
	}
	return f, err
}

func (fs Functions) truth(name, what string) (Function, error) {
	f, err := fs.named(name, what)
	if err == nil && f.Truth == nil {
		err = fmt.Errorf("the checks data names the function %s for %s, a truth value, and %s gives another value", name, what, name)
	}
	return f, err
}
