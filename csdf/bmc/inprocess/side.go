// Package inprocess is the Side of csdf/bmc/explore that a compiled Go
// glue answers by (docs/GO_GLUE.md): its atoms as Go functions and its
// checks module as a checks.Module, in the walk's own process.
package inprocess

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
)

// Guard is a guard atom compiled: whether it holds of its arguments.
type Guard func(args []*value.Value) (bool, error)

// Post is a post atom compiled: the lists of values after the step, of
// its primed arguments in order, it allows from the values of the others.
type Post func(before []*value.Value) ([][]*value.Value, error)

// Atoms are the compiled atoms by their Key.
type Atoms struct {
	Guards map[string]Guard
	Posts  map[string]Post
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
// not: Key in the role Role, guard or post.
type MissingAtomError struct{ Key, Role string }

func (e *MissingAtomError) Error() string {
	return fmt.Sprintf("the %s atom %q is none of the atoms compiled", e.Role, e.Key)
}

// Source is a file of the checks module: its path, as a message names
// it, and its text.
type Source struct{ Path, Text string }

// Side answers the walk by atoms and module, whose files are sources.
type Side struct {
	atoms   Atoms
	module  checks.Module
	sources []Source
}

// New is the Side of atoms and module, whose files are sources.
func New(atoms Atoms, module checks.Module, sources []Source) *Side {
	return &Side{atoms: atoms, module: module, sources: sources}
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

func (s *Side) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	return each(values, func(vs []*value.Value) (*bool, error) { return s.module.Decide(function, vs) })
}

func (s *Side) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	return each(values, func(vs []*value.Value) (*value.Value, error) { return s.module.Apply(function, vs) })
}

func (s *Side) Ghosts(event string, envs []glue.Binding) ([][]*value.Value, error) {
	return each(envs, func(b glue.Binding) ([]*value.Value, error) { return s.module.GhostsAfter(event, b) })
}

func (s *Side) Invariants(envs []glue.Binding) ([][]string, error) {
	return each(envs, s.module.Broken)
}

// Symmetric refuses symmetry reduction: the Go glue does not answer
// symmetric.
func (s *Side) Symmetric(atom clause.AtomWire, params, maps []int, groups [][]string) (string, error) {
	return "", errors.New("the Go glue does not answer symmetric")
}

// ModuleSymmetric refuses symmetry reduction: the Go glue does not answer
// module_symmetric.
func (s *Side) ModuleSymmetric(names, maps []string, groups [][]string) (string, error) {
	return "", errors.New("the Go glue does not answer module_symmetric")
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
