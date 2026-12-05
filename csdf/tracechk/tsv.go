// Package tracechk checks whether an event sequence is a trace of a Composable
// State Diagram when every guard is taken as true, and states what has to hold
// of its clauses for it to be a trace in fact.
package tracechk

import (
	"encoding/csv"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

// TSVHeader is the only column of a trace TSV.
const TSVHeader = "event"

// ReadError says which trace could not be read. Its own message is the one to
// show: unwrapping to the deepest error would drop the name.
type ReadError struct {
	Name string
	Err  error
}

func (e *ReadError) Error() string { return fmt.Sprintf("%s: %s", e.Name, usererr.Message(e.Err)) }
func (e *ReadError) Unwrap() error { return e.Err }
func (e *ReadError) UserFacing()   {}

// ReadTrace reads the trace TSV in r as the trace named name. A failure is a
// *ReadError carrying the name.
func ReadTrace(name string, r io.Reader) (Trace, error) {
	t, err := ReadTSV(r)
	if err != nil {
		return Trace{}, &ReadError{Name: name, Err: err}
	}
	t.Name = name
	return t, nil
}

// ReadTSV reads a trace: a TSV whose header is the single column "event" and
// whose every other row is one event, read as ReadSingleColumnTSV reads it.
// The trace it returns has no name.
func ReadTSV(r io.Reader) (Trace, error) {
	fields, err := ReadSingleColumnTSV(r, TSVHeader)
	if err != nil {
		return Trace{}, fmt.Errorf("tracechk.ReadTSV: %w", err)
	}

	events := make([]string, 0, len(fields))
	for i, field := range fields {
		event := field
		// A trace is what the environment sees, and it never sees tau.
		if event == core.Tau {
			return Trace{}, fmt.Errorf("row %d: %q is internal and cannot appear in a trace", i+2, core.Tau)
		}
		events = append(events, event)
	}
	return Trace{Events: events}, nil
}

// TraceListHeader is the only column of a trace list TSV.
const TraceListHeader = "path"

// ReadTraceListTSV reads a trace list: a TSV whose header is the single column
// "path" and whose every other row is the path of a trace TSV, read as
// ReadSingleColumnTSV reads it. How a relative path resolves is up to the caller.
func ReadTraceListTSV(r io.Reader) ([]string, error) {
	paths, err := ReadSingleColumnTSV(r, TraceListHeader)
	if err != nil {
		return nil, fmt.Errorf("tracechk.ReadTraceListTSV: %w", err)
	}
	return paths, nil
}

// ReadSingleColumnTSV reads a TSV whose header is the single column header and
// returns the field of every other row. It is read as CSV with a tab delimiter,
// so a field may be quoted to hold a tab, a newline or a double quote, and an
// unquoted field is taken literally; a second column is an error. Blank lines
// are skipped, as csv.Reader skips them, so a field can never be empty.
func ReadSingleColumnTSV(r io.Reader, header string) ([]string, error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	cr.FieldsPerRecord = 1

	records, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 || records[0][0] != header {
		return nil, fmt.Errorf("want a header row %q", header)
	}

	fields := make([]string, 0, len(records)-1)
	for _, record := range records[1:] {
		fields = append(fields, record[0])
	}
	return fields, nil
}
