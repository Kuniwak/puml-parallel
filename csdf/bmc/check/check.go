// Package check is the bounded model checker over any model.Model, which
// the bounded model checker as a library (csdf/bmc/driver/bmc) runs: a
// breadth-first traversal (csdf/bmc/bfs) whose findings it folds into
// csdfirbmc's result (csdf/bmc/report).
package check

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// Options are how Explore walks: adding at most MaxStates states, the
// pairs of Jobs states asked at once, telling states by Key (bfs.AsItIs,
// each by itself, for no reduction), following the transitions Reduce
// chooses (bfs.Every, every one, for no reduction).
type Options struct {
	MaxStates int
	Jobs      int
	Key       bfs.Key
	Reduce    bfs.Reduce[model.Labelled]
}

// Explore explores m breadth first by o, asking its parts with ctx; the
// result is the same with any jobs. It is the breadth-first
// traversal (bfs.Traverse), the bounded model checker's visitor
// (visitor.visit) and its folder (folder.fold).
func Explore(ctx context.Context, m model.Model, o Options) (*report.Result, error) {
	initial, err := m.Initial(ctx)
	if broken, ok := errors.AsType[*model.PreconditionError](err); ok {
		return nil, &BreachError{Err: broken}
	}
	if err != nil {
		return nil, err
	}
	f := &folder{}
	r, err := bfs.Traverse(initial, o.MaxStates, o.Jobs, o.Key, func(s model.State) ([]model.Labelled, error) { return m.LabelledTransitions(ctx, s, model.Own(m)) }, model.Labelled.Follow, o.Reduce, visitor{ctx, m}.visit, f.fold)
	if err != nil {
		return nil, breachOf(err, r)
	}
	f.result.Truncated = r.Truncated
	f.result.States = r.Len()
	f.result.Removed = m.Removed()
	return &f.result, nil
}

// BreachError is a precondition of a next-state function a step broke,
// Err, which stops the check (docs/COMPILED_MODEL.md, Preconditions),
// with Trace, the events of a shortest trace reaching the state before
// the step; none of a start state, or of the start edge's post.
type BreachError struct {
	Trace []string
	Err   *model.PreconditionError
}

func (e *BreachError) Error() string {
	if len(e.Trace) == 0 {
		return e.Err.Error()
	}
	return fmt.Sprintf("%v, after the trace %s", e.Err, strings.Join(e.Trace, ", "))
}

func (e *BreachError) Unwrap() error { return e.Err }

// breachOf is err as Explore returns it: a precondition broken asking
// of a state r numbers a BreachError with the trace reaching the state,
// any other error as it is.
func breachOf(err error, r *bfs.Record[model.Labelled]) error {
	broken, isBreach := errors.AsType[*model.PreconditionError](err)
	asked, isAsk := errors.AsType[*bfs.AskError](err)
	if !isBreach || !isAsk {
		return err
	}
	return &BreachError{Trace: finding(asked.ID, r).Trace, Err: broken}
}

// found is what the bounded model checker finds at a state: the
// invariants it breaks and, when it has no pair, that it is stuck, a
// deadlock unless witness says the step a value beyond a sample enables.
type found struct {
	broken  []string
	stuck   bool
	witness string
}

// visitor is the bounded model checker's visitor of the states of m,
// called from several goroutines at once: it keeps nothing, and asks m's
// parts, which are safe for concurrent use (model.Model).
type visitor struct {
	ctx context.Context
	m   model.Model
}

func (v visitor) visit(s model.State, ts []model.Labelled) (found, error) {
	var f found
	broken, err := v.m.Broken(v.ctx, s)
	if err != nil {
		return found{}, err
	}
	f.broken = broken
	if len(ts) > 0 {
		return f, nil
	}
	f.stuck = true
	if f.witness, err = v.m.Witness(v.ctx, s); err != nil {
		return found{}, err
	}
	return f, nil
}

// folder folds what the visitor finds into csdfirbmc's result, each
// finding with a shortest trace reaching it.
type folder struct{ result report.Result }

func (x *folder) fold(id int, f found, r *bfs.Record[model.Labelled]) error {
	for _, name := range f.broken {
		x.result.Violations = append(x.result.Violations, report.Violation{Invariant: name, Finding: finding(id, r)})
	}
	switch {
	case !f.stuck:
	case f.witness == "":
		x.result.Deadlocks = append(x.result.Deadlocks, finding(id, r))
	default:
		x.result.BoundReached = append(x.result.BoundReached, report.BoundReached{Witness: f.witness, Finding: finding(id, r)})
	}
	return nil
}

// finding is the state id as a finding, with the trace reaching it.
func finding(id int, r *bfs.Record[model.Labelled]) report.Finding {
	var trace []string
	for _, t := range r.Path(id) {
		trace = append(trace, t.Event)
	}
	s := r.State(id)
	return report.Finding{State: s.Control, Values: s.Values, Ghosts: s.Ghosts, Trace: trace}
}
