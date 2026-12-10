package explore

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// errMissing is a term that read an entry its map does not have: the
// conjunct reading it is false.
var errMissing = errors.New("an entry its map does not have")

// TermError is a term that cannot be read of the values it is given: a
// name with no value, a map that is none, a field a value has not; what
// csdfirbmc raises as a ValueError.
type TermError struct{ Msg string }

func (e *TermError) Error() string { return e.Msg }

func termErrorf(format string, args ...any) error {
	return &TermError{Msg: fmt.Sprintf(format, args...)}
}

// scope is what a term reads: the values before the step by name, those
// after it, and the values the enclosing ∃s bound, the innermost last.
type scope struct {
	before, after map[string]*value.Value
	bound         []*value.Value
}

func (s scope) binding(v *value.Value) scope {
	return scope{before: s.before, after: s.after, bound: append(slices.Clip(s.bound), v)}
}

// meaning is what the atoms and the functions of the environment mean
// (meaning.go).
type meaning interface {
	// ofEnvironment says whether the environment decides a.
	ofEnvironment(a *atom) bool
	// guard says whether a, which reads no value after the step, holds of
	// args. It may overwrite the elements of args in place (asked puts
	// there what the glue sees of each) but keeps none of args once it
	// returns, and it evaluates no formula, so the caller may reuse args.
	guard(a *atom, args []*value.Value) (bool, error)
	// post gives the values after the step of the primed arguments of a, in
	// order, that it allows from before, the values of the others; types are
	// the types of the primed arguments.
	post(a *atom, before []*value.Value, types []string) ([][]*value.Value, error)
	// postHolds says whether a, which reads values after the step, holds of
	// args, the values of all its arguments.
	postHolds(a *atom, args []*value.Value) (bool, error)
	// apply is the function fn of a term applied to args.
	apply(fn string, args []*value.Value) (*value.Value, error)
	// inputs are the valuations the input function fn returns of ins, the
	// values of its inputs.
	inputs(fn string, ins []*value.Value) ([][]*value.Value, error)
}

// evaluator evaluates clauses: lits gives the value of each literal, atoms
// the meaning of the atoms, carrier the values of a type and familyAt the
// family of each local state, which says what fields an instance there may
// have.
type evaluator struct {
	lits     map[string]*value.Value
	atoms    meaning
	carrier  func(typ string) ([]*value.Value, error)
	familyAt map[string]*family
	obs      observer // told what the walk takes
	// guardArgs is reused for the arguments of each guard atom, which
	// meaning.guard keeps none of; it holds one atom's arguments at a
	// time, so holdsOne must not be re-entered while a guard runs.
	guardArgs []*value.Value
}

func (ev *evaluator) value(t clause.Term, s scope) (*value.Value, error) {
	switch t := t.(type) {
	case clause.Free:
		values := s.before
		if t.Primed {
			values = s.after
		}
		v, ok := values[t.Name]
		if !ok {
			return nil, termErrorf("%s has no value here", show(t))
		}
		return v, nil
	case clause.Bound:
		if t.Index >= len(s.bound) {
			return nil, termErrorf("the bound index %d is bound by no ∃", t.Index)
		}
		return s.bound[len(s.bound)-1-t.Index], nil
	case clause.Index:
		m, err := ev.value(t.Map, s)
		if err != nil {
			return nil, err
		}
		k, err := ev.value(t.Key, s)
		if err != nil {
			return nil, err
		}
		v, ok, err := builtins.Lookup(m, k)
		if err != nil {
			return nil, termErrorf("%v", err)
		}
		if !ok {
			return nil, errMissing
		}
		return v, nil
	case clause.Field:
		r, err := ev.value(t.Of, s)
		if err != nil {
			return nil, err
		}
		return ev.field(r, t.Name)
	case clause.App:
		args, err := ev.values(t.Args, s)
		if err != nil {
			return nil, err
		}
		return ev.atoms.apply(t.Fn, args)
	case clause.Lit:
		return ev.lits[t.Text], nil
	}
	return nil, termErrorf("unknown term %#v", t)
}

// field is the field name of the record or instance r. A field an
// instance does not observe at its state, which another state of its
// family observes, reads as an entry a map has not (errMissing); one no
// state of its family observes is an error.
func (ev *evaluator) field(r *value.Value, name string) (*value.Value, error) {
	fields := r
	if r.Kind() == value.KindRec {
		fields = r.Fields()
		if fam, ok := ev.familyAt[r.State()]; ok && !fam.observedAt(r.State(), name) {
			if slices.ContainsFunc(fam.states, func(s string) bool { return fam.observedAt(s, name) }) {
				return nil, errMissing
			}
			return nil, termErrorf("%v has no field %s: no state of its family observes it", r, name)
		}
	}
	if fields.Kind() != value.KindMap {
		return nil, termErrorf("%v has no field %s", r, name)
	}
	v, ok := fields.GetString(name)
	if !ok {
		return nil, termErrorf("%v has no field %s", r, name)
	}
	return v, nil
}

func (ev *evaluator) values(ts []clause.Term, s scope) ([]*value.Value, error) {
	out := make([]*value.Value, len(ts))
	for i, t := range ts {
		v, err := ev.value(t, s)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// inPlace is how many values a buffer made in place, as the arguments of
// a builtin or the key of a kept answer, holds before append moves them
// to the heap.
const inPlace = 8

// appendValues appends the values of ts to dst, and says whether each is
// present: false, with no error, when one reads what is missing
// (errMissing), so that the formula reading them does not hold.
func (ev *evaluator) appendValues(dst []*value.Value, ts []clause.Term, s scope) ([]*value.Value, bool, error) {
	for _, t := range ts {
		v, err := ev.value(t, s)
		if errors.Is(err, errMissing) {
			return dst, false, nil
		}
		if err != nil {
			return dst, false, err
		}
		dst = append(dst, v)
	}
	return dst, true, nil
}

// holds says whether every conjunct of c holds, evaluated in order until
// one does not.
// Each is a conjunct of a guard the observer is told of.
func (ev *evaluator) holds(c []formula, s scope) (bool, error) {
	return ev.allHold(c, s, ev.obs.conjunct)
}

// allHold says whether every conjunct of c holds, evaluated in order
// until one does not, telling each each conjunct evaluated.
func (ev *evaluator) allHold(c []formula, s scope, each func()) (bool, error) {
	for _, f := range c {
		each()
		ok, err := ev.holdsOne(f, s)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

func (ev *evaluator) holdsOne(f formula, s scope) (bool, error) {
	var ts []clause.Term
	switch f := f.(type) {
	case exists:
		vs, err := ev.carrier(f.typ)
		if err != nil {
			return false, err
		}
		for _, v := range vs {
			ok, err := ev.allHold(f.body, s.binding(v), func() {})
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	case *atom:
		if !slices.Contains(f.wire.Primed, true) {
			args, present, err := ev.appendValues(ev.guardArgs[:0], f.args, s)
			if err != nil || !present {
				return false, err
			}
			ev.guardArgs = args
			return ev.atoms.guard(f, args)
		}
		ts = f.args
	case builtin:
		if !f.keepsArgs() {
			var buf [inPlace]*value.Value
			args, present, err := ev.appendValues(buf[:0], f.args, s)
			if err != nil || !present {
				return false, err
			}
			return holdsBuiltin(f, args)
		}
		ts = f.args
	}
	args, present, err := ev.appendValues(make([]*value.Value, 0, len(ts)), ts, s)
	if err != nil || !present {
		return false, err
	}
	if a, ok := f.(*atom); ok {
		if slices.Contains(a.wire.Primed, true) {
			return ev.atoms.postHolds(a, args)
		}
		return ev.atoms.guard(a, args)
	}
	b := f.(builtin)
	if b.op == clause.OpInputs {
		return ev.inputsHold(b, args)
	}
	return holdsBuiltin(b, args)
}

// inputsHold says whether the values of the fields the @inputs b gives,
// after those of its inputs in args, are among the valuations its
// function returns (csdfbmc/meaning.py, AtomMeaning.inputs_hold).
func (ev *evaluator) inputsHold(b builtin, args []*value.Value) (bool, error) {
	valuations, err := ev.atoms.inputs(b.function, args[:b.inputs])
	if err != nil {
		return false, err
	}
	return builtins.InputsHold(valuations, args[b.inputs:]), nil
}

func holdsBuiltin(b builtin, args []*value.Value) (bool, error) {
	return builtins.Holds(b.op, b.states, args)
}

// show is a term as a message names it.
func show(t clause.Term) string {
	if s, err := clause.PrintTerm(t); err == nil {
		return s
	}
	return fmt.Sprintf("%#v", t)
}
