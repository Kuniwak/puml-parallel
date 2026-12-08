// Package witness is the witness search as a library function of a model
// (docs/COMPILED_MODEL.md, Drivers): a main parses its options with
// csdf/bmc/cliflag and calls Run, and so does a test.
package witness

import (
	"context"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/witness"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
)

// DirError is Run's error of a directory it could not prepare
// (tracedir.Prepare), which the caller names as it was given.
type DirError struct{ Err error }

func (e *DirError) Error() string { return e.Err.Error() }
func (e *DirError) Unwrap() error { return e.Err }

// Options are the witness search's, with no default: the bound of the
// states, the states expanded at once, each positive, the values of the
// functions of the environment the model's checks data leaves to them,
// nil giving none, and the directory, new or empty, the witnesses are
// written under.
type Options struct {
	MaxStates int
	Jobs      int
	Env       map[string]bool
	Dir       string
}

// Run searches the witnesses of the model of m in which the environment
// has the values o.Env gives (model.Prepare), breadth first within
// o.MaxStates states, o.Jobs at once (witness.Search), asking its parts
// with ctx, writes them under o.Dir, which it prepares first
// (tracedir.Prepare, a DirError when it cannot), listing them on stdout (witness.Write), and gives
// them, whose Warnings tell what has no witness. It refuses a bound or a
// number of jobs not positive, and env as model.Prepare does.
func Run(ctx context.Context, m model.Model, o Options, stdout io.Writer) (*witness.Witnesses, error) {
	if o.MaxStates <= 0 {
		return nil, fmt.Errorf("witness.Run: MaxStates %d is not positive", o.MaxStates)
	}
	if o.Jobs <= 0 {
		return nil, fmt.Errorf("witness.Run: Jobs %d is not positive", o.Jobs)
	}
	m, err := model.Prepare(m, o.Env)
	if err != nil {
		return nil, err
	}
	if err := tracedir.Prepare(o.Dir); err != nil {
		return nil, &DirError{Err: err}
	}
	w, err := witness.Search(ctx, m, o.MaxStates, o.Jobs)
	if err != nil {
		return nil, err
	}
	if err := witness.Write(o.Dir, w, stdout); err != nil {
		return nil, err
	}
	return w, nil
}
