package explore

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// What the walk refuses before it starts, as csdfirbmc does
// (csdfbmc/explore.py, Explorer._check_fields, _check_exists and
// _check_literals).

// FieldError is a field of the event of Edge the walk cannot give values:
// Reason says why, and Err, when not nil, what failed.
type FieldError struct {
	Edge, Field, Reason string
	Err                 error
}

func (e *FieldError) Error() string {
	msg := fmt.Sprintf("%s: the field %s %s", e.Edge, e.Field, e.Reason)
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *FieldError) Unwrap() error { return e.Err }

// ExistsError is an ∃ over the type any, whose values the walk would have
// to enumerate, in the clause Where names.
type ExistsError struct{ Where string }

func (e *ExistsError) Error() string {
	return fmt.Sprintf("%s: an ∃ ranges over the type any, which constrains nothing and has no values to range over; bind it over a type TYPES gives", e.Where)
}

// ApplyError is a next-state function, an edge's post in next-state-func
// mode, in the clause Where names: the walk does not evaluate one; the
// model written as code does (docs/COMPILED_MODEL.md, Implementation
// order).
type ApplyError struct{ Where string }

func (e *ApplyError) Error() string {
	return fmt.Sprintf("%s: the walk does not evaluate a next-state function (CSDF-POST-MODE next-state-func); check the model csdfiremit emits", e.Where)
}

// AnyValueError is an any_value, of the variable Var, over the type Type, whose
// values the walk cannot enumerate for Reason, in the clause Where names.
// The walk never ranges it over a sample.
type AnyValueError struct{ Where, Var, Type, Reason string }

func (e *AnyValueError) Error() string {
	return fmt.Sprintf("%s: an any_value ranges %s over the type %q, whose values the walk cannot enumerate: %s", e.Where, e.Var, e.Type, e.Reason)
}

// LiteralError is @eq or @ne, Op, comparing Name with Literal, which no
// value of its type Type is, in the clause Where names.
type LiteralError struct{ Where, Op, Name, Literal, Type string }

func (e *LiteralError) Error() string {
	return fmt.Sprintf("%s: @%s compares %s with the literal %s, which no value of its type %q in TYPES is; write a value of the type, or add the value to it",
		e.Where, e.Op, e.Name, e.Literal, e.Type)
}

// checkFields refuses an edge that receives a field named like a variable
// of its states, over which it would bind, and one that sends a name its
// step does not bind.
func (m *Model) checkFields() error {
	for _, e := range m.edges {
		for _, n := range e.received() {
			if slices.Contains(m.vars[e.src], n) || slices.Contains(m.vars[e.dst], n) {
				return &FieldError{Edge: e.describe(), Field: n, Reason: fmt.Sprintf("is received, but it names a state variable of %s or %s", e.src, e.dst)}
			}
		}
		bound := slices.Concat(m.vars[e.src], e.received())
		for _, f := range e.fields {
			if f.Send && !slices.Contains(bound, f.Name) {
				slices.Sort(bound)
				return &FieldError{Edge: e.describe(), Field: f.Name, Reason: fmt.Sprintf("is sent, but the step does not bind it; it may send %q", bound)}
			}
		}
	}
	return nil
}

// placedClause is a clause of the diagram, where a message names it and
// the types of the fields of its event.
type placedClause struct {
	where  string
	line   int // the line of its edge, 0 for none
	clause []formula
	fields map[string]string
}

func (m *Model) clauses() []placedClause {
	out := []placedClause{{where: "the start edge", line: m.initLine, clause: m.initPost}}
	for i := range m.edges {
		e := &m.edges[i]
		fields := map[string]string{}
		for _, f := range e.fields {
			fields[f.Name] = e.fieldType(f.Name)
		}
		line := core.First(e.drawn).Line
		out = append(out, placedClause{e.describe(), line, e.guard, fields}, placedClause{e.describe(), line, e.post, fields})
	}
	return out
}

// conjunctsIn gives yield each conjunct of c but ∃, with the types of the
// ∃s enclosing it, innermost last.
func conjunctsIn(c []formula, types []string, yield func(f formula, types []string) error) error {
	for _, f := range c {
		if x, ok := f.(exists); ok {
			if err := conjunctsIn(x.body, append(slices.Clip(types), x.typ), yield); err != nil {
				return err
			}
			continue
		}
		if err := yield(f, types); err != nil {
			return err
		}
	}
	return nil
}

// checkAnyValue refuses an any_value over a type ts cannot enumerate, or one that is
// or is built of a sample.
func (m *Model) checkAnyValue(ts typeSet) error {
	var within func(c []formula, where string) error
	within = func(c []formula, where string) error {
		for _, f := range c {
			x, ok := f.(exists)
			if !ok {
				continue
			}
			if x.of != nil {
				reason := ""
				if _, err := ts.carrier(x.typ); err != nil {
					reason = err.Error()
				} else if ts.builtOfSample(x.typ) {
					reason = "TYPES gives a sample of it, and the walk does not range an any_value over a sample"
				}
				if reason != "" {
					return &AnyValueError{Where: where, Var: show(x.of), Type: x.typ, Reason: reason}
				}
			}
			if err := within(x.body, where); err != nil {
				return err
			}
		}
		return nil
	}
	for _, pc := range m.clauses() {
		if err := within(pc.clause, pc.where); err != nil {
			return err
		}
	}
	return nil
}

// checkApply refuses a next-state function, which the walk does not
// evaluate.
func (m *Model) checkApply() error {
	for _, pc := range m.clauses() {
		err := conjunctsIn(pc.clause, nil, func(f formula, _ []string) error {
			if _, ok := f.(apply); ok {
				return &ApplyError{Where: pc.where}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// checkExists refuses an ∃ over the type any, whose values the walk would
// have to enumerate.
func (m *Model) checkExists() error {
	for _, pc := range m.clauses() {
		err := conjunctsIn(pc.clause, nil, func(_ formula, types []string) error {
			if slices.Contains(types, anyType) {
				return &ExistsError{Where: pc.where}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// checkLiterals refuses @eq or @ne of a literal and a variable whose type
// lists every value it has and the literal is none of them: a state
// variable or a field, of the type the diagram declares of it, or a
// variable an ∃ binds, of its type. A type that is a sample may hold the
// literal beyond it.
func (w *walk) checkLiterals() error {
	for _, pc := range w.m.clauses() {
		err := conjunctsIn(pc.clause, nil, func(f formula, types []string) error {
			b, ok := f.(builtin)
			if !ok || (b.op != clause.OpEq && b.op != clause.OpNe) || len(b.args) != 2 {
				return nil
			}
			for _, p := range [][2]clause.Term{{b.args[0], b.args[1]}, {b.args[1], b.args[0]}} {
				lit, ok := p[0].(clause.Lit)
				if !ok {
					continue
				}
				var name, t string
				switch o := p[1].(type) {
				case clause.Free:
					name = o.Name
					if o.Primed {
						name += "'"
					}
					if ft, ok := pc.fields[o.Name]; ok && !o.Primed {
						t = ft
					} else {
						t = w.m.types[o.Name]
					}
				case clause.Bound:
					name, t = "the variable an ∃ binds", types[len(types)-1-o.Index]
				default:
					continue
				}
				d, ok := w.types.domain(t)
				if !ok || w.types.isSample(t) {
					continue
				}
				if !isValueOf(d, w.m.lits[lit.Text]) {
					return &LiteralError{Where: pc.where, Op: string(b.op), Name: name, Literal: lit.Text, Type: t}
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
