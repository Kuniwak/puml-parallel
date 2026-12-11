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

// jsonStep is an event, or the end, ✓.
type jsonStep struct {
	Event string `json:"event,omitempty"`
	End   bool   `json:"end,omitempty"`
}

// ReadJSON reads a trace JSON (WriteJSON). Its field "version" is
// JSONVersion; "steps" are, in order, an object per event, "event" the
// event as the trace writes it, and last, if the trace ends, {"end": true}
// for ✓; "refusals" are the events the diagram refuses after the first
// "after" events. An unknown field is refused, and so is a trace Validate
// refuses. The trace it returns has no name.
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
	for i, s := range *jt.Steps {
		event, err := stepOf(s)
		if err != nil {
			return Trace{}, fmt.Errorf("step %d: %w", i+1, err)
		}
		t.Events = append(t.Events, event)
	}
	for _, jr := range jt.Refusals {
		t.Refusals = append(t.Refusals, Refusal{After: jr.After, Events: jr.Events})
	}
	return t, nil
}

// stepOf is the event of s, ✓ for an end.
func stepOf(s jsonStep) (string, error) {
	switch {
	case s.End && s.Event != "":
		return "", fmt.Errorf(`an "event" %q and an "end": want one`, s.Event)
	case s.End:
		return lts.Tick, nil
	case s.Event == lts.Tick:
		return "", fmt.Errorf(`%q is written {"end": true}`, lts.Tick)
	}
	return s.Event, nil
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
	}
	jt := jsonTrace{Version: JSONVersion, Steps: &steps}
	for _, r := range t.Refusals {
		jt.Refusals = append(jt.Refusals, jsonRefusal{After: r.After, Events: r.Events})
	}
	return jt, nil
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
