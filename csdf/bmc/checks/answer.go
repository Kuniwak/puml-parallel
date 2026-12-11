package checks

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// What a Module answers of a walk's bindings, as csdfbmc.checks_requests
// answers the requests about a checks module. Each function of the module
// is called with what it reads; a panic of it is given back as an error
// naming it.

// UnboundError is a function of the module, What, reading Name, which the
// binding of the step does not bind.
type UnboundError struct{ What, Name string }

func (e *UnboundError) Error() string {
	return fmt.Sprintf("%s reads %s, which this step does not bind", e.What, e.Name)
}

// UndeclaredError is a function Function the module's ENVIRONMENT does not
// give as asked: Want is what was asked of it.
type UndeclaredError struct{ Function, Want string }

func (e *UndeclaredError) Error() string {
	return fmt.Sprintf("the checks module's ENVIRONMENT does not give %q %s", e.Function, e.Want)
}

// GhostsAfter are the values of the ghosts after a step of event, in
// order, from b: a ghost's update of event of what it reads, or its value
// in b when it has none.
func (m Module) GhostsAfter(event string, b protocol.Binding) ([]*value.Value, error) {
	out := make([]*value.Value, len(m.Ghosts))
	for i, g := range m.Ghosts {
		u, ok := g.Updates[event]
		if !ok {
			v, ok := b[g.Name]
			if !ok {
				return nil, &UnboundError{What: fmt.Sprintf("the ghost %s", g.Name), Name: g.Name}
			}
			out[i] = v
			continue
		}
		what := fmt.Sprintf("the update of ghost %s on %s", value.PythonQuote(g.Name), event)
		read, err := reading(b, u.Reads, u.ReadsAll, what)
		if err != nil {
			return nil, err
		}
		v, err := called(what, func() *value.Value { return u.Fn(read) })
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// Broken are the names of the invariants, in order, whose every read b
// binds and that do not hold of it.
func (m Module) Broken(b protocol.Binding) ([]string, error) {
	var out []string
	for _, inv := range m.Invariants {
		what := fmt.Sprintf("the invariant %s", value.PythonQuote(inv.Name))
		read, err := reading(b, inv.Reads, inv.ReadsAll, what)
		if err != nil {
			continue
		}
		holds, err := called(what, func() bool { return inv.Holds(read) })
		if err != nil {
			return nil, err
		}
		if !holds {
			out = append(out, inv.Name)
		}
	}
	return out, nil
}

// Decide is the truth ENVIRONMENT gives the function fn of args; a Given
// of nothing, which Check refuses, is an error.
func (m Module) Decide(fn string, args []*value.Value) (*bool, error) {
	g, ok := m.Environment[fn]
	switch {
	case !ok, g.apply != nil:
		return nil, &UndeclaredError{Function: fn, Want: "as an atom"}
	case g.truth != nil:
		t := *g.truth
		return &t, nil
	case g.decide != nil:
		t, err := called(fmt.Sprintf("the function %s", fn), func() bool { return g.decide(args...) })
		if err != nil {
			return nil, err
		}
		return &t, nil
	}
	return nil, givenNothing(fn)
}

// Apply is the value ENVIRONMENT gives the function fn, which a term
// applies, of args.
func (m Module) Apply(fn string, args []*value.Value) (*value.Value, error) {
	g, ok := m.Environment[fn]
	if !ok || g.apply == nil {
		return nil, &UndeclaredError{Function: fn, Want: "as a function a term applies"}
	}
	return called(fmt.Sprintf("the function %s", fn), func() *value.Value { return g.apply(args...) })
}

// reading is b restricted to reads, or b itself when all; a read b does
// not bind is an UnboundError.
func reading(b protocol.Binding, reads []string, all bool, what string) (protocol.Binding, error) {
	if all {
		return b, nil
	}
	out := make(protocol.Binding, len(reads))
	for _, n := range reads {
		v, ok := b[n]
		if !ok {
			return nil, &UnboundError{What: what, Name: n}
		}
		out[n] = v
	}
	return out, nil
}

// called is f's result, or its panic as an error naming what.
func called[T any](what string, f func() T) (out T, err error) {
	defer spec.CatchAll(&err, what)
	return f(), nil
}
