package guard

import (
	"context"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Step is a step of a run at the state it leaves: the leaves of each edge
// out of that state (Out), and those of the edge it takes (Taken), none
// of ✓ and none of the last step of a run, at the state after its last
// event, which takes no edge.
type Step struct {
	Out   []Leaves
	Taken *Leaves
}

// Run is the steps of a run of a model performing a trace, in order.
type Run []Step

// ErrTooManyRuns is the error of a trace more than the bound of runs
// perform at a point.
var ErrTooManyRuns = fmt.Errorf("too many runs")

// partial is a run so far: its steps up to the state at, ended by ✓ when
// done.
type partial struct {
	steps Run
	at    model.State
	done  bool
}

// Replay are the runs of m performing events, a trace's (lts.Tick for
// ✓): from each initial state, the steps of τ before each event, none
// revisiting a state between two events, then a step whose event, as a
// trace writes it (model.TraceEvent), is the event, of m's own sources;
// none after the last event. Each run ends with the step at the state
// after its last event, unless it ends in ✓. More than maxRuns runs of a
// prefix are ErrTooManyRuns; a model giving no leaves is ErrNoLeaves.
func Replay(ctx context.Context, m model.Model, events []string, maxRuns int) ([]Run, error) {
	if m.Leaves() == nil {
		return nil, fmt.Errorf("guard.Replay: %w", ErrNoLeaves)
	}
	initial, err := m.Initial(ctx)
	if err != nil {
		return nil, fmt.Errorf("guard.Replay: %w", err)
	}
	r := replay{ctx: ctx, m: m, edges: m.Edges(), max: maxRuns}
	runs := make([]partial, len(initial))
	for i, s := range initial {
		runs[i] = partial{at: s}
	}
	for i, e := range events {
		var next []partial
		for _, p := range runs {
			if err := r.perform(p.steps, p.at, e, []value.State{p.at.Key()}, &next); err != nil {
				return nil, fmt.Errorf("guard.Replay: event %d: %w", i+1, err)
			}
		}
		runs = next
	}
	out := make([]Run, 0, len(runs))
	for _, p := range runs {
		if p.done {
			out = append(out, p.steps)
			continue
		}
		last, err := Out(ctx, m, p.at)
		if err != nil {
			return nil, fmt.Errorf("guard.Replay: %w", err)
		}
		out = append(out, append(slices.Clip(p.steps), Step{Out: last}))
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
func (r replay) perform(steps Run, s model.State, event string, seen []value.State, next *[]partial) error {
	ls, err := r.m.LabelledTransitions(r.ctx, s, model.Own(r.m))
	if err != nil {
		return err
	}
	out, err := Out(r.ctx, r.m, s)
	if err != nil {
		return err
	}
	for _, l := range ls {
		e, err := model.TraceEvent(r.edges, l)
		if err != nil {
			return err
		}
		if e != event && e != "" {
			continue
		}
		step := Step{Out: out}
		if taken, ok, err := Taken(r.ctx, r.m, s, l); err != nil {
			return err
		} else if ok {
			step.Taken = &taken
		}
		after := append(slices.Clip(steps), step)
		if e == event {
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
