package tracechk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// JSONVersion is the version of the trace JSON, its field "version". It
// follows the versions 1 and 2 of the trace TSV it replaces; a reader
// refuses any other.
const JSONVersion = 3

// jsonTrace is a trace JSON: a step per event, an end step for ✓ last, and
// the refusals along it.
type jsonTrace struct {
	Version  int           `json:"version"`
	Refusals []jsonRefusal `json:"refusals,omitempty"`
	Steps    *[]jsonStep   `json:"steps"`
}

type jsonRefusal struct {
	After  int      `json:"after"`
	Events []string `json:"events"`
}

// jsonStep is an event, or the end, ✓, with the guards of the steps of a
// run up to it.
type jsonStep struct {
	Event string     `json:"event,omitempty"`
	End   bool       `json:"end,omitempty"`
	Guard *jsonGuard `json:"guard,omitempty"`
}

// jsonGuard is the guards of the τ steps before an event and of its own
// step: the edge it takes, which an end does not, and those it does not.
type jsonGuard struct {
	Tau     []jsonTauStep `json:"tau,omitempty"`
	Taken   *jsonEdge     `json:"taken,omitempty"`
	Untaken []jsonEdge    `json:"untaken,omitempty"`
}

type jsonTauStep struct {
	Taken   *jsonEdge  `json:"taken"`
	Untaken []jsonEdge `json:"untaken,omitempty"`
}

type jsonEdge struct {
	Edge      int        `json:"edge"`
	Conjuncts *[][]*bool `json:"conjuncts"`
}

// ReadJSON reads a trace JSON (WriteJSON). Its field "version" is
// JSONVersion; "steps" are, in order, an object per event, "event" the
// event as the trace writes it, and last, if the trace ends, {"end": true}
// for ✓; "refusals" are the events the diagram refuses after the first
// "after" events. A step's "guard" gives the values of the guards of the
// steps of a run up to it (Trace.Guards): "tau", the τ steps before it,
// each the edge taken and those not taken, then the edge its own step
// takes, "taken", which an end does not, and "untaken". An edge is its
// index, "edge", and per conjunct a value per leaf, "conjuncts". An unknown
// field is refused. The trace it returns has no name, and Guards nil when
// no step gives a guard.
func ReadJSON(r io.Reader) (Trace, error) {
	t, err := readJSON(r)
	if err != nil {
		return Trace{}, fmt.Errorf("tracechk.ReadJSON: %w", err)
	}
	return t, nil
}

func readJSON(r io.Reader) (Trace, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var jt jsonTrace
	if err := dec.Decode(&jt); err != nil {
		return Trace{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Trace{}, errors.New("something after the trace: want one trace per file")
	}
	if jt.Version != JSONVersion {
		return Trace{}, fmt.Errorf("a trace JSON of version %d: want version %d", jt.Version, JSONVersion)
	}
	if jt.Steps == nil {
		return Trace{}, errors.New(`no "steps": want a list, empty for the empty trace`)
	}
	t := Trace{Events: []string{}}
	guarded := false
	for i, s := range *jt.Steps {
		event, steps, err := readStepJSON(s, i == len(*jt.Steps)-1)
		if err != nil {
			return Trace{}, fmt.Errorf("step %d: %w", i+1, err)
		}
		guarded = guarded || steps != nil
		t.Events = append(t.Events, event)
		t.Guards = append(t.Guards, steps)
	}
	if !guarded {
		t.Guards = nil
	}
	for i, jr := range jt.Refusals {
		r, err := readRefusalJSON(jr, len(t.Events))
		if err != nil {
			return Trace{}, fmt.Errorf("refusal %d: %w", i+1, err)
		}
		t.Refusals = append(t.Refusals, r)
	}
	return t, nil
}

// readStepJSON is the event of s, ✓ for an end, and the guard steps up to
// it; last says whether s is the last step, the only one that may end.
func readStepJSON(s jsonStep, last bool) (string, []GuardStep, error) {
	event := s.Event
	switch {
	case s.End && event != "":
		return "", nil, fmt.Errorf(`an "event" %q and an "end": want one`, event)
	case s.End && !last:
		return "", nil, fmt.Errorf("nothing happens after the end, which may only be the last step")
	case s.End:
		event = lts.Tick
	case event == lts.Tick:
		return "", nil, fmt.Errorf(`%q is written {"end": true}`, lts.Tick)
	default:
		if err := validEvent(event); err != nil {
			return "", nil, err
		}
	}
	if s.Guard == nil {
		return event, nil, nil
	}
	steps, err := readGuardJSON(*s.Guard, s.End)
	if err != nil {
		return "", nil, fmt.Errorf("guard: %w", err)
	}
	return event, steps, nil
}

// validEvent says why event cannot be an event of a trace, nil if it can.
func validEvent(event string) error {
	if event == "" {
		return errors.New(`no "event": want an event or "end"`)
	}
	// A trace is what the environment sees, and it never sees tau.
	if event == core.Tau {
		return fmt.Errorf("%q is internal and cannot appear in a trace", core.Tau)
	}
	return RefusePseudo(event)
}

func readGuardJSON(g jsonGuard, end bool) ([]GuardStep, error) {
	var steps []GuardStep
	for i, tau := range g.Tau {
		if tau.Taken == nil {
			return nil, fmt.Errorf(`tau step %d: no "taken": a tau step takes an edge`, i+1)
		}
		step, err := readGuardStepJSON(tau.Taken, tau.Untaken)
		if err != nil {
			return nil, fmt.Errorf("tau step %d: %w", i+1, err)
		}
		steps = append(steps, step)
	}
	switch {
	case end && g.Taken != nil:
		return nil, errors.New(`an end takes no edge with a guard: want no "taken"`)
	case !end && g.Taken == nil:
		return nil, errors.New(`no "taken": an event takes an edge`)
	}
	step, err := readGuardStepJSON(g.Taken, g.Untaken)
	if err != nil {
		return nil, err
	}
	return append(steps, step), nil
}

func readGuardStepJSON(taken *jsonEdge, untaken []jsonEdge) (GuardStep, error) {
	var step GuardStep
	if taken != nil {
		e, err := readEdgeJSON(*taken)
		if err != nil {
			return GuardStep{}, fmt.Errorf("taken: %w", err)
		}
		step.Taken = &e
	}
	for i, je := range untaken {
		e, err := readEdgeJSON(je)
		if err != nil {
			return GuardStep{}, fmt.Errorf("untaken %d: %w", i+1, err)
		}
		step.Untaken = append(step.Untaken, e)
	}
	return step, nil
}

func readEdgeJSON(je jsonEdge) (EdgeGuard, error) {
	if je.Edge < 0 {
		return EdgeGuard{}, fmt.Errorf("edge %d: want an index of the diagram's edges, from 0", je.Edge)
	}
	if je.Conjuncts == nil {
		return EdgeGuard{}, errors.New(`no "conjuncts": want a list of a list of leaf values per conjunct, empty for a guard of none`)
	}
	values := make([][]bool, len(*je.Conjuncts))
	for i, leaves := range *je.Conjuncts {
		if len(leaves) == 0 {
			return EdgeGuard{}, fmt.Errorf("conjunct %d of no leaf", i+1)
		}
		values[i] = make([]bool, len(leaves))
		for j, leaf := range leaves {
			if leaf == nil {
				return EdgeGuard{}, fmt.Errorf("conjunct %d, leaf %d: want true or false", i+1, j+1)
			}
			values[i][j] = *leaf
		}
	}
	return EdgeGuard{Edge: je.Edge, Values: values}, nil
}

func readRefusalJSON(jr jsonRefusal, events int) (Refusal, error) {
	if jr.After < 0 || jr.After > events {
		return Refusal{}, fmt.Errorf(`"after" %d: want from 0 to the %d events of the trace`, jr.After, events)
	}
	if len(jr.Events) == 0 {
		return Refusal{}, errors.New(`no "events": want the events refused`)
	}
	for _, e := range jr.Events {
		if e == "" {
			return Refusal{}, errors.New("an empty event")
		}
		if e == core.Tau {
			return Refusal{}, fmt.Errorf("%q is internal and cannot be refused", core.Tau)
		}
		if err := RefusePseudo(e); err != nil {
			return Refusal{}, err
		}
	}
	return Refusal{After: jr.After, Events: jr.Events}, nil
}

// WriteJSON writes t as ReadJSON reads it, a step and a refusal per line.
// It refuses a trace ReadJSON would not read back: one with guards not one
// per event, an end taking an edge, an event or a τ step taking none, ✓
// not last, or a refusal after more events than it has.
func WriteJSON(w io.Writer, t Trace) error {
	jt, err := jsonOf(t)
	if err != nil {
		return fmt.Errorf("tracechk.WriteJSON: %w", err)
	}
	if err := writeJSONLines(w, jt); err != nil {
		return fmt.Errorf("tracechk.WriteJSON: %w", err)
	}
	return nil
}

func jsonOf(t Trace) (jsonTrace, error) {
	if t.Guards != nil && len(t.Guards) != len(t.Events) {
		return jsonTrace{}, fmt.Errorf("%d guards for %d events: give one per event", len(t.Guards), len(t.Events))
	}
	steps := make([]jsonStep, len(t.Events))
	for i, e := range t.Events {
		end := e == lts.Tick
		if end && i != len(t.Events)-1 {
			return jsonTrace{}, fmt.Errorf("event %d: nothing happens after %q, which may only end a trace", i+1, lts.Tick)
		}
		steps[i] = jsonStep{Event: e, End: end}
		if end {
			steps[i].Event = ""
		}
		if t.Guards == nil || t.Guards[i] == nil {
			continue
		}
		g, err := jsonGuardOf(t.Guards[i], end)
		if err != nil {
			return jsonTrace{}, fmt.Errorf("event %d: %w", i+1, err)
		}
		steps[i].Guard = &g
	}
	jt := jsonTrace{Version: JSONVersion, Steps: &steps}
	for i, r := range t.Refusals {
		if r.After < 0 || r.After > len(t.Events) {
			return jsonTrace{}, fmt.Errorf("refusal %d: after %d of %d events", i+1, r.After, len(t.Events))
		}
		jt.Refusals = append(jt.Refusals, jsonRefusal{After: r.After, Events: r.Events})
	}
	return jt, nil
}

func jsonGuardOf(steps []GuardStep, end bool) (jsonGuard, error) {
	var g jsonGuard
	for _, s := range steps[:len(steps)-1] {
		if s.Taken == nil {
			return jsonGuard{}, errors.New("a tau step taking no edge")
		}
		g.Tau = append(g.Tau, jsonTauStep{Taken: jsonEdgeOf(s.Taken), Untaken: jsonEdgesOf(s.Untaken)})
	}
	own := steps[len(steps)-1]
	switch {
	case end && own.Taken != nil:
		return jsonGuard{}, errors.New("an end taking an edge")
	case !end && own.Taken == nil:
		return jsonGuard{}, errors.New("an event taking no edge")
	}
	if own.Taken != nil {
		g.Taken = jsonEdgeOf(own.Taken)
	}
	g.Untaken = jsonEdgesOf(own.Untaken)
	return g, nil
}

func jsonEdgeOf(e *EdgeGuard) *jsonEdge {
	values := make([][]*bool, len(e.Values))
	for i, leaves := range e.Values {
		values[i] = make([]*bool, len(leaves))
		for j := range leaves {
			values[i][j] = &leaves[j]
		}
	}
	return &jsonEdge{Edge: e.Edge, Conjuncts: &values}
}

func jsonEdgesOf(es []EdgeGuard) []jsonEdge {
	var out []jsonEdge
	for i := range es {
		out = append(out, *jsonEdgeOf(&es[i]))
	}
	return out
}

// writeJSONLines writes jt indented by its fields, each refusal and step
// compact on a line of its own.
func writeJSONLines(w io.Writer, jt jsonTrace) error {
	var b strings.Builder
	fmt.Fprintf(&b, "{\n  \"version\": %d,\n", jt.Version)
	if len(jt.Refusals) > 0 {
		b.WriteString("  \"refusals\": [")
		for i, r := range jt.Refusals {
			if err := writeElement(&b, r, i == 0); err != nil {
				return err
			}
		}
		b.WriteString("\n  ],\n")
	}
	b.WriteString("  \"steps\": [")
	for i, s := range *jt.Steps {
		if err := writeElement(&b, s, i == 0); err != nil {
			return err
		}
	}
	if len(*jt.Steps) > 0 {
		b.WriteString("\n  ")
	}
	b.WriteString("]\n}\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// writeElement writes v compact on a line of its own, after a comma unless
// it is the first.
func writeElement(b *strings.Builder, v any, first bool) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	if !first {
		b.WriteString(",")
	}
	b.WriteString("\n    ")
	b.Write(bytes.TrimSuffix(buf.Bytes(), []byte("\n")))
	return nil
}
