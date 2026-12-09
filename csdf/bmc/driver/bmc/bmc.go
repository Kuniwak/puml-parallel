// Package bmc is the bounded model checker as a library function of a
// model (docs/COMPILED_MODEL.md, Drivers): a main parses its options with
// csdf/bmc/cliflag and calls Run, and so does a test.
package bmc

import (
	"context"
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/check"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/por"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Options are the bounded model checker's, with no default: the bound of
// the states, the states expanded at once, each positive, and the values
// of the functions of the environment the model's checks data leaves to
// them, nil giving none.
type Options struct {
	MaxStates int
	Jobs      int
	Env       map[string]bool
	// POR reduces the walk by the independence the model's diagram is
	// annotated with (model.Labels.Independent, por.Ample).
	POR bool
	// Symmetry stores a state by the representative of its renamings
	// the model gives (model.Labels.Symmetric).
	Symmetry bool
	// Stats says what the model counted each edge take
	// (model.Labels.Counting).
	Stats bool
}

// ErrNotRenaming is Run refusing Symmetry of a model that renames nothing
// (model.Labels.Symmetric).
var ErrNotRenaming = errors.New("--symmetry: the model renames nothing of its states")

// ErrNotCounting is Run refusing Stats of a model that counts nothing
// (model.Labels.Counting).
var ErrNotCounting = errors.New("--stats: the model counts nothing of what its edges take")

// Reductions are the reductions o uses, by the names csdfirbmc's report
// gives them, in its order: "por" for POR, then "symmetry" for Symmetry.
func (o Options) Reductions() []string {
	var out []string
	if o.POR {
		out = append(out, "por")
	}
	if o.Symmetry {
		out = append(out, "symmetry")
	}
	return out
}

// ErrNotAnnotated is Run refusing POR of a model whose diagram no pass
// annotated with its independence.
var ErrNotAnnotated = errors.New("--por: the model's diagram is not annotated with the independence of its instances; annotate it first with csdfirpor CHECKS < DIAGRAM.json")

// Run explores the model of m in which the environment has the values
// o.Env gives (model.Prepare), breadth first within o.MaxStates states,
// o.Jobs at once (check.Explore), asking its parts with ctx. It refuses
// a bound or a number of jobs not positive, env as model.Prepare does,
// o.POR of a model not annotated (ErrNotAnnotated) and o.Stats of a model
// counting nothing (ErrNotCounting).
func Run(ctx context.Context, m model.Model, o Options) (*report.Result, error) {
	if o.MaxStates <= 0 {
		return nil, fmt.Errorf("bmc.Run: MaxStates %d is not positive", o.MaxStates)
	}
	if o.Jobs <= 0 {
		return nil, fmt.Errorf("bmc.Run: Jobs %d is not positive", o.Jobs)
	}
	reduce := bfs.Every[model.Labelled]
	if o.POR {
		independent := m.Independent()
		if independent == nil {
			return nil, ErrNotAnnotated
		}
		var err error
		if reduce, err = por.Ample(independent, m.Edges()); err != nil {
			return nil, err
		}
	}
	m, err := model.Prepare(m, o.Env)
	if err != nil {
		return nil, err
	}
	key, err := keyOf(m, o.Symmetry)
	if err != nil {
		return nil, err
	}
	if !o.Stats {
		return check.Explore(ctx, m, check.Options{MaxStates: o.MaxStates, Jobs: o.Jobs, Key: key, Reduce: reduce})
	}
	m, stats := m.Counting()
	if stats == nil {
		return nil, ErrNotCounting
	}
	r, err := check.Explore(ctx, m, check.Options{MaxStates: o.MaxStates, Jobs: o.Jobs, Key: key, Reduce: reduce})
	if err != nil {
		return nil, err
	}
	if r.Stats, err = stats(); err != nil {
		return nil, err
	}
	return r, nil
}

// keyOf is what the walk of m tells a state by: with symmetry, the
// representative of its renamings m gives, refusing a model renaming
// nothing (ErrNotRenaming); each state by itself without.
func keyOf(m model.Model, symmetry bool) (bfs.Key, error) {
	if !symmetry {
		return bfs.AsItIs, nil
	}
	representative, err := m.Symmetric()
	if err != nil {
		return nil, err
	}
	if representative == nil {
		return nil, ErrNotRenaming
	}
	return func(s model.State) (value.State, error) {
		r, err := representative(s)
		if err != nil {
			return nil, err
		}
		return r.Key(), nil
	}, nil
}
