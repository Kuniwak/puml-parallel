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
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Reductions are the reductions chosen, at least one: the state variables
// outside the cone of influence removed (explore.Coned), the maps whose
// instances move independently annotated for --por
// (explore.Independence), and what --symmetry renames annotated as
// SYMMETRIC declares (explore.SymmetryAnnotated).
type Reductions struct {
	Cone, POR, Symmetry bool
}

// Properties are what the reductions are decided by, each asked only when
// a reduction chosen needs it: Reads, what the checks data's properties
// read (the cone and the independence); Symmetric, the checks data's
// types and SYMMETRIC (the symmetry).
type Properties struct {
	Reads     func() (glue.Checks, error)
	Symmetric func() (glue.Checks, error)
}

// ErrNoReduction is the refusal of Reductions choosing none.
var ErrNoReduction = errors.New("give -cone, -por or -symmetry: the reductions to shrink the diagram by")

// Shrink is the diagram's JSON raw, as csdfpromote -format json prints it,
// shrunk by the reductions r chooses, decided by p, in order: the cone
// first, so the others see the diagram without what it removes. Each
// writes its key into the annotation explore.Annotation.
func Shrink(raw []byte, r Reductions, p Properties) ([]byte, error) {
	if !r.Cone && !r.POR && !r.Symmetry {
		return nil, ErrNoReduction
	}
	steps := []struct {
		chosen bool
		apply  func([]byte) ([]byte, error)
	}{
		{r.Cone, ofReads(explore.Coned, p.Reads)},
		{r.POR, ofReads(explore.Independence, p.Reads)},
		{r.Symmetry, symmetric(p.Symmetric)},
	}
	for _, s := range steps {
		if !s.chosen {
			continue
		}
		var err error
		if raw, err = s.apply(raw); err != nil {
			return nil, fmt.Errorf("shrink.Shrink: %w", err)
		}
	}
	return raw, nil
}

// ofReads applies the reduction reduce, decided by what reads says the
// properties read.
func ofReads(reduce func(source io.Reader, checks glue.Checks) ([]byte, error), reads func() (glue.Checks, error)) func([]byte) ([]byte, error) {
	return func(raw []byte) ([]byte, error) {
		c, err := reads()
		if err != nil {
			return nil, err
		}
		return reduce(bytes.NewReader(raw), c)
	}
}

// symmetric annotates the symmetry SYMMETRIC declares, as given says it.
func symmetric(given func() (glue.Checks, error)) func([]byte) ([]byte, error) {
	return func(raw []byte) ([]byte, error) {
		c, err := given()
		if err != nil {
			return nil, err
		}
		var doc core.DiagramDoc
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, err
		}
		d, err := doc.Diagram()
		if err != nil {
			return nil, err
		}
		return explore.SymmetryAnnotated(raw, d, c)
	}
}
