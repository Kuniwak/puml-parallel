package tracechk

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// Validate says why t is no trace a reader takes or a writer writes, nil
// when it is one: each event is visible and not empty, ✓ (lts.Tick) only
// last; each refusal comes after at most every event and lists visible events.
func Validate(t Trace) error {
	if err := validate(t); err != nil {
		return fmt.Errorf("tracechk.Validate: %w", err)
	}
	return nil
}

func validate(t Trace) error {
	for i, e := range t.Events {
		if err := validEvent(e); err != nil {
			return fmt.Errorf("event %d: %w", i+1, err)
		}
		if e == lts.Tick && i != len(t.Events)-1 {
			return fmt.Errorf("event %d: nothing happens after %q, which may only end a trace", i+1, lts.Tick)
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
