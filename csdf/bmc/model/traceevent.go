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

// TracedEvent is an event of a trace as the Go glue reads it: ✓, or a
// channel and its fields, each a value or, written as a name, any value.
type TracedEvent struct {
	tick    bool
	channel string
	fields  []tracedField
}

// tracedField is a field of a TracedEvent: its direction and its value,
// nil of any value.
type tracedField struct {
	send bool
	v    *value.Value
}

// ParseTracedEvent reads an event of a trace (core.ParseEvent), each
// field's text a literal of the Go glue or a name standing for any value
// (value.ParseGoLiteral); a field neither is an error.
func ParseTracedEvent(text string) (TracedEvent, error) {
	if text == lts.Tick {
		return TracedEvent{tick: true}, nil
	}
	channel, parts, err := core.SplitEvent(text, core.FieldNameOrValue)
	if err != nil {
		return TracedEvent{}, fmt.Errorf("model.ParseTracedEvent: %w", err)
	}
	fields := make([]tracedField, len(parts))
	for i, p := range parts {
		v, _, err := value.ParseGoLiteral(p.Name)
		if err != nil {
			return TracedEvent{}, fmt.Errorf("model.ParseTracedEvent: %q: %w", text, err)
		}
		fields[i] = tracedField{send: p.Send, v: v}
	}
	return TracedEvent{channel: channel, fields: fields}, nil
}

// Matches says whether the pair l, of the edges of its model, performs e:
// ✓ of ✓ alone; otherwise a visible event of e's channel, a field of each
// direction in order, each of e's value (value.Equal) or of any when e
// names it. τ matches no event.
func (e TracedEvent) Matches(edges []Edge, l Labelled) bool {
	if l.Edge < 0 || e.tick {
		return l.Edge < 0 && e.tick
	}
	edge := edges[l.Edge]
	if edge.Channel != e.channel || edge.Channel == core.Tau || len(edge.Fields) != len(e.fields) || len(l.Values) != len(e.fields) {
		return false
	}
	for i, f := range e.fields {
		if edge.Fields[i].Send != f.send || (f.v != nil && !value.Equal(f.v, l.Values[i])) {
			return false
		}
	}
	return true
}
