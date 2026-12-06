package checks

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Function is a function of the DEFS the checks data names: the names of
// its parameters, which are the names it reads, and its body, Value for a
// function of a value or Truth for a function of a truth value, one of the
// two.
type Function struct {
	Params []string
	Value  func(args ...*value.Value) *value.Value
	Truth  func(args ...*value.Value) bool
}

// Functions are the functions of the DEFS by name.
type Functions map[string]Function

// ModuleOf is the checks module of the checks data raw (ReadData), each
// FUNCTION it names the function of fs (Data.Module).
func ModuleOf(raw []byte, fs Functions) (Module, error) {
	d, err := ReadData(raw)
	if err != nil {
		return Module{}, err
	}
	return d.Module(fs)
}

// Module is the checks module d gives, each FUNCTION it names the function
// of fs: an update and an application of a value, an invariant and a
// decision of a truth value; each reads the names of its parameters.
func (d *Data) Module(fs Functions) (Module, error) {
	m := Module{Types: d.Types, Symmetric: d.Symmetric, Environment: map[string]Given{}}
	for _, g := range d.Ghosts {
		ghost := Ghost{Name: g.Name, Initial: g.Initial, Updates: map[string]Update{}}
		for _, ev := range sortedKeys(g.Updates) {
			name := g.Updates[ev]
			f, err := fs.valued(name, fmt.Sprintf("the update of the ghost %s on %s", g.Name, ev))
			if err != nil {
				return Module{}, err
			}
			ghost.Updates[ev] = Update{Reads: f.Params, Fn: func(b glue.Binding) *value.Value { return f.Value(bound(b, f.Params)...) }}
		}
		m.Ghosts = append(m.Ghosts, ghost)
	}
	for _, inv := range d.Invariants {
		f, err := fs.truth(inv.Holds, "the invariant "+inv.Name)
		if err != nil {
			return Module{}, err
		}
		m.Invariants = append(m.Invariants, Invariant{Name: inv.Name, Reads: f.Params, Holds: func(b glue.Binding) bool { return f.Truth(bound(b, f.Params)...) }})
	}
	for _, name := range sortedKeys(d.Environment) {
		given := d.Environment[name]
		what := "the function of the environment " + name
		switch {
		case given.Truth != nil:
			m.Environment[name] = Truth(*given.Truth)
		case given.Decide != "":
			f, err := fs.truth(given.Decide, what)
			if err != nil {
				return Module{}, err
			}
			m.Environment[name] = Decide(f.Truth)
		case given.Apply != "":
			f, err := fs.valued(given.Apply, what)
			if err != nil {
				return Module{}, err
			}
			m.Environment[name] = Apply(f.Value)
		default:
			m.Environment[name] = Leave()
		}
	}
	return m, m.Check()
}

// bound are the values b gives names, in order.
func bound(b glue.Binding, names []string) []*value.Value {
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

func (fs Functions) valued(name, what string) (Function, error) {
	f, err := fs.named(name, what)
	if err == nil && f.Value == nil {
		err = fmt.Errorf("the checks data names the function %s for %s, a value, and %s gives a truth value", name, what, name)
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
