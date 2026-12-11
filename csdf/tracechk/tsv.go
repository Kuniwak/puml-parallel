// Package tracechk checks whether an event sequence is a trace of a Composable
// State Diagram when every guard is taken as true, and states what has to hold
// of its clauses for it to be a trace in fact.
package tracechk

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

// TSVHeader is the only column of an event list TSV: an event per row
// (ReadSingleColumnTSV).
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

// ReadTrace reads the trace JSON in r (ReadJSON) as the trace named name.
// A failure is a *ReadError carrying the name. A trace TSV, which the
// releases before read, is refused, pointing to its conversion.
func ReadTrace(name string, r io.Reader) (Trace, error) {
	t, err := readTrace(r)
	if err != nil {
		return Trace{}, &ReadError{Name: name, Err: err}
	}
	t.Name = name
	return t, nil
}

// errTSV is the error of a trace TSV given where a trace JSON is read.
var errTSV = errors.New("a trace TSV is no longer read: convert it to a trace JSON with csdftraceconv (docs/GLUE_COMMANDS.md, Migration)")

// readTrace reads r as ReadJSON does, refusing a trace TSV with errTSV.
func readTrace(r io.Reader) (Trace, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return Trace{}, err
	}
	if isTSV(data) {
		return Trace{}, errTSV
	}
	return ReadJSON(bytes.NewReader(data))
}

// isTSV says whether data starts as a trace TSV does: with the row of the
// kind "csdf-trace" of version 2, or with a header of version 1.
func isTSV(data []byte) bool {
	first, _, _ := strings.Cut(string(data), "\n")
	cells := strings.Split(strings.TrimSuffix(first, "\r"), "\t")
	return cells[0] == "csdf-trace" || slices.Contains(cells, TSVHeader)
}

// TraceListHeader is the only column of a trace list TSV.
const TraceListHeader = "path"

// ReadTraceFiles reads the trace list in r and, as ReadTrace reads it, the
// trace JSON at each path it lists, named by its path, in the list's order.
// A relative path is taken from the working directory.
func ReadTraceFiles(r io.Reader) ([]Trace, error) {
	paths, err := ReadTraceListTSV(r)
	if err != nil {
		return nil, fmt.Errorf("tracechk.ReadTraceFiles: %w", err)
	}
	traces := make([]Trace, 0, len(paths))
	for _, path := range paths {
		t, err := ReadTraceFile(path)
		if err != nil {
			return nil, fmt.Errorf("tracechk.ReadTraceFiles: %w", err)
		}
		traces = append(traces, t)
	}
	return traces, nil
}

// ReadTraceFile reads, as ReadTrace reads it, the trace JSON at path, named
// by its path.
func ReadTraceFile(path string) (Trace, error) {
	f, err := os.Open(path)
	if err != nil {
		return Trace{}, err
	}
	defer f.Close()
	return ReadTrace(path, f)
}

// ReadTraceListTSV reads a trace list: a TSV whose header is the single column
// "path" and whose every other row is the path of a trace JSON, read as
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
