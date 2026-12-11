package tracechk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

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
// index, "edge", and per conjunct a value per leaf, "conjuncts": true, false, or null for a
// leaf not evaluated. An unknown
// field is refused, and so is a trace Validate refuses. The trace it returns has no name, and Guards nil when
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
	t, err := traceOf(jt)
	if err != nil {
		return Trace{}, err
	}
	return t, validate(t)
}

// traceOf is the trace jt writes, refusing what only a trace JSON can
// write wrong; Validate judges the rest.
func traceOf(jt jsonTrace) (Trace, error) {
	if jt.Version != JSONVersion {
		return Trace{}, fmt.Errorf("a trace JSON of version %d: want version %d", jt.Version, JSONVersion)
	}
	if jt.Steps == nil {
		return Trace{}, errors.New(`no "steps": want a list, empty for the empty trace`)
	}
	t := Trace{Events: []string{}}
	guarded := false
	for i, s := range *jt.Steps {
		event, steps, err := stepOf(s)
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
	for _, jr := range jt.Refusals {
		t.Refusals = append(t.Refusals, Refusal{After: jr.After, Events: jr.Events})
	}
	return t, nil
}

// stepOf is the event of s, ✓ for an end, and the guard steps up to it.
func stepOf(s jsonStep) (string, []GuardStep, error) {
	event := s.Event
	switch {
	case s.End && event != "":
		return "", nil, fmt.Errorf(`an "event" %q and an "end": want one`, event)
	case s.End:
		event = lts.Tick
	case event == lts.Tick:
		return "", nil, fmt.Errorf(`%q is written {"end": true}`, lts.Tick)
	}
	if s.Guard == nil {
		return event, nil, nil
	}
	steps, err := guardOf(*s.Guard)
	if err != nil {
		return "", nil, fmt.Errorf("guard: %w", err)
	}
	return event, steps, nil
}

func guardOf(g jsonGuard) ([]GuardStep, error) {
	var steps []GuardStep
	for i, tau := range g.Tau {
		step, err := guardStepOf(tau.Taken, tau.Untaken)
		if err != nil {
			return nil, fmt.Errorf("tau step %d: %w", i+1, err)
		}
		steps = append(steps, step)
	}
	step, err := guardStepOf(g.Taken, g.Untaken)
	if err != nil {
		return nil, err
	}
	return append(steps, step), nil
}

func guardStepOf(taken *jsonEdge, untaken []jsonEdge) (GuardStep, error) {
	var step GuardStep
	if taken != nil {
		e, err := edgeOf(*taken)
		if err != nil {
			return GuardStep{}, fmt.Errorf("taken: %w", err)
		}
		step.Taken = &e
	}
	for i, je := range untaken {
		e, err := edgeOf(je)
		if err != nil {
			return GuardStep{}, fmt.Errorf("untaken %d: %w", i+1, err)
		}
		step.Untaken = append(step.Untaken, e)
	}
	return step, nil
}

func edgeOf(je jsonEdge) (EdgeGuard, error) {
	if je.Conjuncts == nil {
		return EdgeGuard{}, errors.New(`no "conjuncts": want a list of a list of leaf values per conjunct, empty for a guard of none`)
	}
	return EdgeGuard{Edge: je.Edge, Values: *je.Conjuncts}, nil
}

// WriteJSON writes t as ReadJSON reads it, a step and a refusal per line.
// It refuses a trace Validate refuses, which ReadJSON would not read back.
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
	if err := validate(t); err != nil {
		return jsonTrace{}, err
	}
	steps := make([]jsonStep, len(t.Events))
	for i, e := range t.Events {
		steps[i] = jsonStep{Event: e}
		if e == lts.Tick {
			steps[i] = jsonStep{End: true}
		}
		if t.Guards != nil && t.Guards[i] != nil {
			g := jsonGuardOf(t.Guards[i])
			steps[i].Guard = &g
		}
	}
	jt := jsonTrace{Version: JSONVersion, Steps: &steps}
	for _, r := range t.Refusals {
		jt.Refusals = append(jt.Refusals, jsonRefusal{After: r.After, Events: r.Events})
	}
	return jt, nil
}

// jsonGuardOf is steps, which Validate takes, as a step's guard.
func jsonGuardOf(steps []GuardStep) jsonGuard {
	var g jsonGuard
	for _, s := range steps[:len(steps)-1] {
		g.Tau = append(g.Tau, jsonTauStep{Taken: jsonEdgeOf(s.Taken), Untaken: jsonEdgesOf(s.Untaken)})
	}
	own := steps[len(steps)-1]
	if own.Taken != nil {
		g.Taken = jsonEdgeOf(own.Taken)
	}
	g.Untaken = jsonEdgesOf(own.Untaken)
	return g
}

func jsonEdgeOf(e *EdgeGuard) *jsonEdge {
	values := e.Values
	if values == nil {
		values = [][]*bool{}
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
