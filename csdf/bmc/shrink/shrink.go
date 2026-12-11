// Package shrink is the shrinking of a diagram for bounded model checking
// (csdfirbmcshrink): the reductions chosen, each decided by what the
// checks data reads, applied to a diagram's JSON in one order. Only
// bounded model checking reads what it writes, so no pass over CSDF-IR
// depends on the checks data.
package shrink

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Reductions are the reductions chosen, at least one: the state variables
// outside the cone of influence removed (explore.Coned), the maps whose
// instances move independently annotated for --por
// (explore.Independence), and what --symmetry renames annotated as
// SYMMETRIC declares (explore.SymmetryAnnotated).
type Reductions struct {
	Cone, POR, Symmetry bool
}

// None says whether r chooses no reduction.
func (r Reductions) None() bool { return !r.Cone && !r.POR && !r.Symmetry }

// Properties are what the reductions are decided by, each asked only when
// a reduction chosen needs it: Reads, what the checks data's properties
// read (the cone and the independence); Symmetric, the checks data's
// types and SYMMETRIC (the symmetry).
type Properties struct {
	Reads     func() (protocol.Checks, error)
	Symmetric func() (protocol.Checks, error)
}

// Glue is what a glue tells of checks data: what its properties read, and
// the values of its types (gluelaunch.Lazy).
type Glue interface {
	Reads() (protocol.Checks, error)
	Types() (json.RawMessage, error)
}

// PropertiesOf are the Properties of the checks data data as g tells them.
func PropertiesOf(data *checks.Data, g Glue) Properties {
	return Properties{
		Reads:     g.Reads,
		Symmetric: func() (protocol.Checks, error) { return data.GlueGiven(g.Types) },
	}
}

// ErrNoReduction is the refusal of Reductions choosing none.
var ErrNoReduction = errors.New("no reduction chosen")

// Shrink is the diagram's JSON raw, as csdfpromote -format json prints it,
// shrunk by the reductions r chooses, decided by p, in order: the cone
// first, so the others see the diagram without what it removes. Each
// writes its key into the annotation explore.Annotation; every key of raw
// this release does not read is written as it is read.
func Shrink(raw []byte, r Reductions, p Properties) ([]byte, error) {
	if r.None() {
		return nil, ErrNoReduction
	}
	steps := []struct {
		chosen bool
		decide func() (protocol.Checks, error)
		apply  func(raw []byte, c protocol.Checks) ([]byte, error)
	}{
		{r.Cone, p.Reads, func(raw []byte, c protocol.Checks) ([]byte, error) { return explore.Coned(bytes.NewReader(raw), c) }},
		{r.POR, p.Reads, func(raw []byte, c protocol.Checks) ([]byte, error) {
			return explore.Independence(bytes.NewReader(raw), c)
		}},
		{r.Symmetry, p.Symmetric, func(raw []byte, c protocol.Checks) ([]byte, error) {
			d, err := core.ReadDiagramLenient(raw)
			if err != nil {
				return nil, err
			}
			return explore.SymmetryAnnotated(raw, d, c)
		}},
	}
	for _, s := range steps {
		if !s.chosen {
			continue
		}
		c, err := s.decide()
		if err != nil {
			return nil, fmt.Errorf("shrink.Shrink: %w", err)
		}
		if raw, err = s.apply(raw, c); err != nil {
			return nil, fmt.Errorf("shrink.Shrink: %w", err)
		}
	}
	return raw, nil
}
