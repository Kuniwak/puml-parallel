// Package inprocess is the Side of csdf/bmc/explore that a compiled Go
// glue answers by (docs/glues/go.md): its atoms as Go functions and its
// checks module as a checks.Module, in the walk's own process.
package inprocess

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Guard is a guard atom compiled: whether it holds of its arguments.
type Guard func(args []*value.Value) (bool, error)

// Post is a post atom compiled: the lists of values after the step, of
// its primed arguments in order, it allows from the values of the others.
type Post func(before []*value.Value) ([][]*value.Value, error)

// Transform is a next-state function compiled: the records it returns of
// the values of its holes before the step, each from the names of the
// diagram to their values after it (docs/NEXT_STATE_FUNCTIONS.md,
// Next-state functions).
type Transform func(before []*value.Value) ([]map[string]*value.Value, error)

// Input is an input function compiled: the valuations it returns of the
// values of its inputs, each the values of the fields it gives in its
// order (docs/NEXT_STATE_FUNCTIONS.md, Input functions).
type Input func(ins []*value.Value) ([][]*value.Value, error)

// Atoms are the compiled atoms and next-state functions by their Key, and
// the input functions by their names.
type Atoms struct {
	Guards     map[string]Guard
	Posts      map[string]Post
	Transforms map[string]Transform
	Inputs     map[string]Input
}

// Key is the atom a as its table knows it: its text with each hole
// written $_N, N the argument it reads, followed by ' when the argument is
// after the step.
func Key(a clause.AtomWire) string {
	var b strings.Builder
	b.WriteString(a.Text[0])
	for i, h := range a.Holes {
		b.WriteString("$_" + strconv.Itoa(h))
		if a.Primed[h] {
			b.WriteString("'")
		}
		b.WriteString(a.Text[i+1])
	}
	return b.String()
}

// MissingAtomError is an atom a Side was asked about that its tables have
// not: Key in the role Role, guard, post or transform.
type MissingAtomError struct{ Key, Role string }

func (e *MissingAtomError) Error() string {
	return fmt.Sprintf("the %s atom %q is none of the atoms compiled", e.Role, e.Key)
}

// Source is a file of the checks module or of the definitions: its path,
// as a message names it, and its text.
type Source struct{ Path, Text string }

// Module is the checks module of a compiled Go glue: its tables, and its
// files and those of the definitions, which symmetry reduction reads.
type Module struct {
	Checks  checks.Module
	Sources []Source
	Defs    []Source
}

// MissingInputError is an input function a Side was asked about that its
// table has not.
type MissingInputError struct{ Function string }

func (e *MissingInputError) Error() string {
	return fmt.Sprintf("the input function %s is none of the input functions compiled", e.Function)
}

// Side answers the walk by atoms and module. It keeps nothing of its own
// and is asked from several goroutines at once, so the atoms, the input
// functions and the functions of the definitions module calls must be
// safe for concurrent use, as functions of their arguments alone are
// (docs/glues/go.md).
type Side struct {
	atoms  Atoms
	module checks.Module
}

// New is the Side of atoms and module.
func New(atoms Atoms, module checks.Module) *Side {
	return &Side{atoms: atoms, module: module}
}

func (s *Side) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	f, ok := s.atoms.Guards[Key(atom)]
	if !ok {
		return nil, &MissingAtomError{Key: Key(atom), Role: "guard"}
	}
	return each(values, f)
}

func (s *Side) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	f, ok := s.atoms.Posts[Key(atom)]
	if !ok {
		return nil, &MissingAtomError{Key: Key(atom), Role: "post"}
	}
	return each(values, f)
}

// Transform is, per list of values of the holes of the next-state function
// post, the records it returns.
func (s *Side) Transform(post clause.AtomWire, values [][]*value.Value) ([][]map[string]*value.Value, error) {
	f, ok := s.atoms.Transforms[Key(post)]
	if !ok {
		return nil, &MissingAtomError{Key: Key(post), Role: "transform"}
	}
	return each(values, f)
}

func (s *Side) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	return each(values, func(vs []*value.Value) (*bool, error) { return s.module.Decide(function, vs) })
}

func (s *Side) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	return each(values, func(vs []*value.Value) (*value.Value, error) { return s.module.Apply(function, vs) })
}

func (s *Side) Ghosts(event string, envs []protocol.Binding) ([][]*value.Value, error) {
	return each(envs, func(b protocol.Binding) ([]*value.Value, error) { return s.module.GhostsAfter(event, b) })
}

func (s *Side) Invariants(envs []protocol.Binding) ([][]string, error) {
	return each(envs, s.module.Broken)
}

func (s *Side) Inputs(function string, values [][]*value.Value) ([][][]*value.Value, error) {
	f, ok := s.atoms.Inputs[function]
	if !ok {
		return nil, &MissingInputError{Function: function}
	}
	return each(values, f)
}

// each is f of each of xs, in order, or the first error.
func each[X, Y any](xs []X, f func(X) (Y, error)) ([]Y, error) {
	out := make([]Y, len(xs))
	for i, x := range xs {
		y, err := f(x)
		if err != nil {
			return nil, err
		}
		out[i] = y
	}
	return out, nil
}
