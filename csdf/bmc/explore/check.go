package explore

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
)

// What the walk refuses before it starts, as csdfbmc does
// (csdfbmc/explore.py, Explorer._check_fields, _check_exists and
// _check_literals).

// checkFields refuses an edge that receives a field named like a variable
// of its states, over which it would bind, and one that sends a name its
// step does not bind.
func (m *Model) checkFields() error {
	for _, e := range m.edges {
		for _, n := range e.received() {
			if slices.Contains(m.vars[e.src], n) || slices.Contains(m.vars[e.dst], n) {
				return fmt.Errorf("%s at line %d receives %q, which names a state variable of %s or %s", e.event, e.line, n, e.src, e.dst)
			}
		}
		bound := slices.Concat(m.vars[e.src], e.received())
		for _, f := range e.fields {
			if f.Send && !slices.Contains(bound, f.Name) {
				slices.Sort(bound)
				return fmt.Errorf("%s at line %d sends %q, which the step does not bind; it may send %q", e.event, e.line, f.Name, bound)
			}
		}
	}
	return nil
}

// placedClause is a clause of the diagram, where a message names it and
// the types of the fields of its event.
type placedClause struct {
	where  string
	clause []formula
	fields map[string]string
}

func (m *Model) clauses() []placedClause {
	out := []placedClause{{where: "the start edge", clause: m.initPost}}
	for i := range m.edges {
		e := &m.edges[i]
		fields := map[string]string{}
		for _, f := range e.fields {
			fields[f.Name] = e.fieldType(f.Name)
		}
		out = append(out, placedClause{e.describe(), e.guard, fields}, placedClause{e.describe(), e.post, fields})
	}
	for _, x := range m.ends {
		out = append(out, placedClause{where: "the end edge from " + x.src, clause: x.guard})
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

// checkExists refuses an ∃ over the type any, whose values the walk would
// have to enumerate.
func (m *Model) checkExists() error {
	for _, pc := range m.clauses() {
		err := conjunctsIn(pc.clause, nil, func(_ formula, types []string) error {
			if slices.Contains(types, anyType) {
				return fmt.Errorf("%s: an ∃ ranges over the type any, which constrains nothing and has no values to range over; bind it over a type TYPES gives", pc.where)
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
					return fmt.Errorf("%s: @%s compares %s with the literal %s, which no value of its type %q in TYPES is; write a value of the type, or add the value to it",
						pc.where, b.op, name, lit.Text, t)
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
