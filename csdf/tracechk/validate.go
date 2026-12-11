package tracechk

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// Validate says why t is no trace a reader takes or a writer writes, nil
// when it is one: each event is visible and not empty, ✓ (lts.Tick) only
// last; Guards are nil or one per event, each nil or the τ steps before it,
// each taking an edge, then its own step, which takes an edge unless its
// event is ✓; an edge's index is from 0 and a conjunct has a leaf; each
// refusal comes after at most every event and lists visible events.
func Validate(t Trace) error {
	if err := validate(t); err != nil {
		return fmt.Errorf("tracechk.Validate: %w", err)
	}
	return nil
}

func validate(t Trace) error {
	if t.Guards != nil && len(t.Guards) != len(t.Events) {
		return fmt.Errorf("%d guards for %d events: give one per event", len(t.Guards), len(t.Events))
	}
	for i, e := range t.Events {
		if err := validEvent(e); err != nil {
			return fmt.Errorf("event %d: %w", i+1, err)
		}
		if e == lts.Tick && i != len(t.Events)-1 {
			return fmt.Errorf("event %d: nothing happens after %q, which may only end a trace", i+1, lts.Tick)
		}
		if t.Guards == nil || t.Guards[i] == nil {
			continue
		}
		if err := validGuard(t.Guards[i], e == lts.Tick); err != nil {
			return fmt.Errorf("event %d: %w", i+1, err)
		}
	}
	for i, r := range t.Refusals {
		if err := validRefusal(r, len(t.Events)); err != nil {
			return fmt.Errorf("refusal %d: %w", i+1, err)
		}
	}
	return nil
}

// validEvent says why event can be neither performed nor refused in a
// trace, nil if it can; ✓ can be both.
func validEvent(event string) error {
	if event == "" {
		return errors.New("an empty event")
	}
	// A trace is what the environment sees, and it never sees tau.
	if event == core.Tau {
		return fmt.Errorf("%q is internal and cannot appear in a trace", core.Tau)
	}
	return RefusePseudo(event)
}

func validGuard(steps []GuardStep, end bool) error {
	if len(steps) == 0 {
		return errors.New("a guard of no step: give nil for none")
	}
	last := len(steps) - 1
	for i, s := range steps {
		switch {
		case i < last && s.Taken == nil:
			return fmt.Errorf("tau step %d takes no edge", i+1)
		case i == last && end && s.Taken != nil:
			return errors.New("an end takes no edge with a guard")
		case i == last && !end && s.Taken == nil:
			return errors.New("an event takes an edge")
		}
		if s.Taken != nil {
			if err := validEdge(*s.Taken); err != nil {
				return err
			}
		}
		for _, e := range s.Untaken {
			if err := validEdge(e); err != nil {
				return err
			}
		}
	}
	return nil
}

func validEdge(e EdgeGuard) error {
	if e.Edge < 0 {
		return fmt.Errorf("edge %d: want an index of the diagram's edges, from 0", e.Edge)
	}
	for i, leaves := range e.Values {
		if len(leaves) == 0 {
			return fmt.Errorf("edge %d: conjunct %d of no leaf", e.Edge, i+1)
		}
	}
	return nil
}

func validRefusal(r Refusal, events int) error {
	if r.After < 0 || r.After > events {
		return fmt.Errorf("after %d: want from 0 to the %d events of the trace", r.After, events)
	}
	if len(r.Events) == 0 {
		return errors.New("no event: want the events refused")
	}
	for _, e := range r.Events {
		if err := validEvent(e); err != nil {
			return err
		}
	}
	return nil
}
