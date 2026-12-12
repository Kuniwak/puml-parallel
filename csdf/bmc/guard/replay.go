package guard

import (
	"context"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Step is a step of a run at the state it leaves: the leaves of each edge
// out of that state (Out), and those of the edge it takes (Taken), none
// of ✓ and none of the last step of a run, at the state after its last
// event, which takes no edge.
type Step struct {
	Out   []Leaves
	Taken *Leaves
}

// Run is a run of a model performing a trace: its Steps, in order, and
// whether it goes on past the trace's last event by steps of τ
// (AfterEnd), a run the one stopping at that event also matches.
type Run struct {
	Steps    []Step
	AfterEnd bool
}

// ErrTooManyRuns is the error of a trace more than the bound of runs
// perform at a point.
var ErrTooManyRuns = fmt.Errorf("too many runs")

// partial is a run so far: its steps up to the state at, ended by ✓ when
// done.
type partial struct {
	steps []Step
	at    model.State
	done  bool
}

// Replay are the runs of m performing events, a trace's (lts.Tick for
// ✓): from each initial state, the steps of τ before each event, none
// revisiting a state between two events, then a step performing the event
// as the Go glue reads it (model.TracedEvent), of m's own sources. Each
// run ends with the step at the state after its last event, unless it
// ends in ✓; one not ending in ✓ goes on, as further runs AfterEnd, by
// each sequence of τ steps from there revisiting no state. An event the
// Go glue cannot read is an error. More than maxRuns runs of a prefix, or
// of the whole trace with those going on, are ErrTooManyRuns; a model
// giving no leaves is ErrNoLeaves.
func Replay(ctx context.Context, m model.Model, events []string, maxRuns int) ([]Run, error) {
	if m.Leaves() == nil {
		return nil, fmt.Errorf("guard.Replay: %w", ErrNoLeaves)
	}
	initial, err := m.Initial(ctx)
	if err != nil {
		return nil, fmt.Errorf("guard.Replay: %w", err)
	}
	traced := make([]model.TracedEvent, len(events))
	for i, e := range events {
		t, err := model.ParseTracedEvent(e)
		if err != nil {
			return nil, fmt.Errorf("guard.Replay: event %d: %w", i+1, err)
		}
		traced[i] = t
	}
	r := replay{ctx: ctx, m: m, edges: m.Edges(), max: maxRuns}
	runs := make([]partial, len(initial))
	for i, s := range initial {
		runs[i] = partial{at: s}
	}
	for i, e := range traced {
		var next []partial
		for _, p := range runs {
			if err := r.perform(p.steps, p.at, e, []value.State{p.at.Key()}, &next); err != nil {
				return nil, fmt.Errorf("guard.Replay: event %d: %w", i+1, err)
			}
		}
		runs = next
	}
	var out []Run
	for _, p := range runs {
		if p.done {
			if err := r.emit(&out, Run{Steps: p.steps}); err != nil {
				return nil, fmt.Errorf("guard.Replay: %w", err)
			}
			continue
		}
		if err := r.end(&out, p.steps, p.at, false, []value.State{p.at.Key()}); err != nil {
			return nil, fmt.Errorf("guard.Replay: after the last event: %w", err)
		}
	}
	if out == nil {
		out = []Run{}
	}
	return out, nil
}

type replay struct {
	ctx   context.Context
	m     model.Model
	edges []model.Edge
	max   int
}

// perform appends to next the runs of steps, at s, performing event after
// steps of τ to states not in seen.
func (r replay) perform(steps []Step, s model.State, event model.TracedEvent, seen []value.State, next *[]partial) error {
	ls, err := r.m.LabelledTransitions(r.ctx, s, model.Own(r.m))
	if err != nil {
		return err
	}
	out, err := Out(r.ctx, r.m, s)
	if err != nil {
		return err
	}
	for _, l := range ls {
		performs := event.Matches(r.edges, l)
		if !performs && !r.tau(l) {
			continue
		}
		step, err := r.step(s, out, l)
		if err != nil {
			return err
		}
		after := append(slices.Clip(steps), step)
		if performs {
			if len(*next) == r.max {
				return fmt.Errorf("%w: more than %d", ErrTooManyRuns, r.max)
			}
			*next = append(*next, partial{steps: after, at: l.Next, done: l.Edge < 0})
			continue
		}
		key := l.Next.Key()
		if slices.ContainsFunc(seen, key.Equal) {
			continue
		}
		if err := r.perform(after, l.Next, event, append(slices.Clip(seen), key), next); err != nil {
			return err
		}
	}
	return nil
}

// emit appends run to out, ErrTooManyRuns when out holds the bound.
func (r replay) emit(out *[]Run, run Run) error {
	if len(*out) == r.max {
		return fmt.Errorf("%w: more than %d", ErrTooManyRuns, r.max)
	}
	*out = append(*out, run)
	return nil
}

// end appends to out the run of steps ending at s, afterEnd when it went
// past the last event, and those going on from s by τ to states not in
// seen.
func (r replay) end(out *[]Run, steps []Step, s model.State, afterEnd bool, seen []value.State) error {
	last, err := Out(r.ctx, r.m, s)
	if err != nil {
		return err
	}
	if err := r.emit(out, Run{Steps: append(slices.Clip(steps), Step{Out: last}), AfterEnd: afterEnd}); err != nil {
		return err
	}
	ls, err := r.m.LabelledTransitions(r.ctx, s, model.Own(r.m))
	if err != nil {
		return err
	}
	for _, l := range ls {
		key := l.Next.Key()
		if !r.tau(l) || slices.ContainsFunc(seen, key.Equal) {
			continue
		}
		step, err := r.step(s, last, l)
		if err != nil {
			return err
		}
		if err := r.end(out, append(slices.Clip(steps), step), l.Next, true, append(slices.Clip(seen), key)); err != nil {
			return err
		}
	}
	return nil
}

// tau says the pair l takes an edge of τ.
func (r replay) tau(l model.Labelled) bool { return l.Edge >= 0 && r.edges[l.Edge].Channel == core.Tau }

// step is the step at s, of the leaves out the edges out of s give,
// taking the pair l.
func (r replay) step(s model.State, out []Leaves, l model.Labelled) (Step, error) {
	step := Step{Out: out}
	taken, ok, err := Taken(r.ctx, r.m, s, l)
	if err != nil {
		return Step{}, err
	}
	if ok {
		step.Taken = &taken
	}
	return step, nil
}
