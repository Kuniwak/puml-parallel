package checks

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Call writes the call of the FUNCTION name of the DEFS of the Go
// expressions args, as the generated code reaches the DEFS.
type Call func(name string, args []string) string

// GoModule is what WriteModule writes: the Go source of the function
// Module and whether it uses the DEFS (by Call), package glue and package
// value, which the file holding it imports.
type GoModule struct {
	Source                 string
	UsesDefs, Glue, Values bool
}

// WriteModule writes the checks module d gives, each FUNCTION it names
// the function of fs (Module), as Go code: Module() returns a
// checks.Module literal of the domains and values written as the Go calls
// that build them and each FUNCTION called by call, its arguments the
// names it reads of the binding or, in the environment, its arguments in
// order (docs/GO_GLUE.md, Checks data as code). It writes of the plan
// Module builds of, and refuses a FUNCTION as Module does.
func (d *Data) WriteModule(fs Functions, call Call) (GoModule, error) {
	p, err := d.plan(fs)
	if err != nil {
		return GoModule{}, err
	}
	w := moduleWriter{call: call}
	w.line("func Module() checks.Module {\n\treturn checks.Module{\n\t\tTypes: map[string]checks.Domain{")
	for _, name := range slices.Sorted(maps.Keys(d.Types)) {
		w.Values = w.Values || d.Types[name].listsValues()
		w.line("\t\t\t%q: %s,", name, d.Types[name].GoExpr())
	}
	w.line("\t\t},")
	if len(d.Symmetric) > 0 {
		w.line("\t\tSymmetric: %s,", value.GoStrings(d.Symmetric))
	}
	if len(p.ghosts) > 0 {
		w.Glue, w.Values = true, true
		w.line("\t\tGhosts: []checks.Ghost{")
		for _, g := range p.ghosts {
			updates := make([]string, len(g.updates))
			for i, u := range g.updates {
				updates[i] = fmt.Sprintf("%q: {Reads: %s, Fn: func(b glue.Binding) *value.Value { return %s }}", u.key, value.GoStrings(u.f.Params), w.bound(u))
			}
			w.line("\t\t\t{Name: %q, Initial: %s, Updates: map[string]checks.Update{%s}},", g.name, value.GoExpr(g.initial), strings.Join(updates, ", "))
		}
		w.line("\t\t},")
	}
	if len(p.invariants) > 0 {
		w.Glue = true
		w.line("\t\tInvariants: []checks.Invariant{")
		for _, inv := range p.invariants {
			w.line("\t\t\t{Name: %q, Reads: %s, Holds: func(b glue.Binding) bool { return %s }},", inv.key, value.GoStrings(inv.f.Params), w.bound(inv))
		}
		w.line("\t\t},")
	}
	w.line("\t\tEnvironment: map[string]checks.Given{")
	for _, e := range p.environment {
		w.line("\t\t\t%q: %s,", e.key, w.given(e))
	}
	w.line("\t\t},\n\t}\n}")
	w.Source = w.b.String()
	return w.GoModule, nil
}

type moduleWriter struct {
	GoModule
	b    strings.Builder
	call Call
}

func (w *moduleWriter) line(format string, args ...any) {
	fmt.Fprintf(&w.b, format+"\n", args...)
}

// called is the call of e's FUNCTION of args.
func (w *moduleWriter) called(e planned, args []string) string {
	w.UsesDefs = true
	return w.call(e.name, args)
}

// bound is the call of e's FUNCTION of the values the binding b gives its
// parameters.
func (w *moduleWriter) bound(e planned) string {
	args := make([]string, len(e.f.Params))
	for i, p := range e.f.Params {
		args[i] = fmt.Sprintf("b[%q]", p)
	}
	return w.called(e, args)
}

// given is how e gives a function of the environment, its FUNCTION called
// of its arguments in order.
func (w *moduleWriter) given(e planned) string {
	args := make([]string, len(e.f.Params))
	for i := range args {
		args[i] = fmt.Sprintf("args[%d]", i)
	}
	switch {
	case e.truth != nil:
		return fmt.Sprintf("checks.Truth(%t)", *e.truth)
	case e.f.Truth != nil:
		w.Values = true
		return "checks.Decide(func(args ...*value.Value) bool { return " + w.called(e, args) + " })"
	case e.f.Value != nil:
		w.Values = true
		return "checks.Apply(func(args ...*value.Value) *value.Value { return " + w.called(e, args) + " })"
	}
	return "checks.Leave()"
}
