package model

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// IREvent is the event of e as the IR writes it.
func (e Edge) IREvent() core.Event {
	fields := make([]core.Field, len(e.Fields))
	for i, f := range e.Fields {
		fields[i] = core.Field{Name: f.Name, Send: f.Send}
	}
	return core.Event{Channel: e.Channel, Fields: fields}
}

// TraceEvent is the event of the pair l, of the edges of its model, as a
// trace writes it (core.FormatEvent), each value a literal of the Go
// glue (value.GoLiteral): ✓ (lts.Tick) for ✓, "" for τ, an edge of the IR's channel
// tau. A pair whose values are not one per field of its edge, a value of
// no literal, or one an event cannot hold, is an error.
func TraceEvent(edges []Edge, l Labelled) (string, error) {
	if l.Edge < 0 {
		return lts.Tick, nil
	}
	e := edges[l.Edge].IREvent()
	if e.Channel == core.Tau {
		return "", nil
	}
	if len(l.Values) != len(e.Fields) {
		return "", fmt.Errorf("the pair %q of the edge #%d (%s) gives %d values for %d fields", l.Event, l.Edge, e.Label(), len(l.Values), len(e.Fields))
	}
	texts := make([]string, len(l.Values))
	for i, v := range l.Values {
		t, err := value.GoLiteral(v)
		if err != nil {
			return "", fmt.Errorf("the pair %q of the edge #%d (%s): %w", l.Event, l.Edge, e.Label(), err)
		}
		texts[i] = t
	}
	return core.FormatEvent(e, texts)
}
