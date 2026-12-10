// Package tracechk checks whether an event sequence is a trace of a Composable
// State Diagram when every guard is taken as true, and states what has to hold
// of its clauses for it to be a trace in fact.
package tracechk

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

// Kind and Version are the first row of a trace TSV: the kind of the file
// and the version of its format. A reader refuses any other row there, so
// that a trace written by an older release is written again.
const (
	Kind    = "csdf-trace"
	Version = "2"
)

// TSVHeader is the column of a trace TSV every one has.
const TSVHeader = "event"

// RefuseHeader is the column of a trace TSV that states refusals; a trace
// TSV may lack it.
const RefuseHeader = "refuse"

// GuardHeader is the column of a trace TSV that gives the values of the
// guards of the steps up to each event (Trace.Guards); a trace TSV may lack
// it.
const GuardHeader = "guard"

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

// ReadTSV reads a trace: a TSV whose first row is Kind and Version, and
// whose header, the next row, is the column "event" and, in any order,
// the columns "refuse" and "guard", if any. It is read as CSV with a tab
// delimiter, as ReadSingleColumnTSV reads a TSV, blank lines skipped. Each
// other row is one event, then the events, separated by single spaces, the
// diagram refuses after the trace up to that event (Refusal). A row whose
// event is empty states a refusal without a new event, so its refuse may not
// be empty; that is how a refusal before the first event is written. A
// guard cell gives the steps up to its row's event (readGuard), empty for
// none; a row of no event has none. ✓
// (lts.Tick) is termination: it may be refused, and may be an event only
// as the last; [*] is refused for it. The trace it returns has no name.
func ReadTSV(r io.Reader) (Trace, error) {
	t, err := readTSV(r)
	if err != nil {
		return Trace{}, fmt.Errorf("tracechk.ReadTSV: %w", err)
	}
	return t, nil
}

func readTSV(r io.Reader) (Trace, error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	// The version row has a width of its own; the header's binds the rest.
	cr.FieldsPerRecord = -1

	records, err := cr.ReadAll()
	if err != nil {
		return Trace{}, err
	}
	if err := versionOf(records); err != nil {
		return Trace{}, err
	}
	records = records[1:]
	if len(records) == 0 {
		return Trace{}, headerError("nothing")
	}
	eventCol, refuseCol, guardCol, err := traceColumns(records[0])
	if err != nil {
		return Trace{}, err
	}

	t := Trace{Events: []string{}}
	if guardCol >= 0 {
		t.Guards = [][]GuardStep{}
	}
	for i, record := range records[1:] {
		row := i + 3
		if len(record) != len(records[0]) {
			return Trace{}, fmt.Errorf("row %d: %d fields under a header of %d", row, len(record), len(records[0]))
		}
		event := record[eventCol]
		// A trace is what the environment sees, and it never sees tau.
		if event == core.Tau {
			return Trace{}, fmt.Errorf("row %d: %q is internal and cannot appear in a trace", row, core.Tau)
		}
		if err := RefusePseudo(event); err != nil {
			return Trace{}, fmt.Errorf("row %d: %w", row, err)
		}
		if event != "" && Ended(t.Events) {
			return Trace{}, fmt.Errorf("row %d: nothing happens after %q, which may only end a trace", row, lts.Tick)
		}
		refused := ""
		if refuseCol >= 0 {
			refused = record[refuseCol]
		}
		if event == "" && refused == "" {
			return Trace{}, fmt.Errorf("row %d: an empty %q needs a %q", row, TSVHeader, RefuseHeader)
		}
		if guardCol >= 0 {
			steps, err := readGuard(event, record[guardCol])
			if err != nil {
				return Trace{}, fmt.Errorf("row %d: %w", row, err)
			}
			if event != "" {
				t.Guards = append(t.Guards, steps)
			}
		}
		if event != "" {
			t.Events = append(t.Events, event)
		}
		if refused == "" {
			continue
		}
		events, err := refusedEvents(refused)
		if err != nil {
			return Trace{}, fmt.Errorf("row %d: %w", row, err)
		}
		t.Refusals = append(t.Refusals, Refusal{After: len(t.Events), Events: events})
	}
	return t, nil
}

// versionOf says why the first of records is not the row of Kind and
// Version, or nil.
func versionOf(records [][]string) error {
	want := []string{Kind, Version}
	if len(records) > 0 && slices.Equal(records[0], want) {
		return nil
	}
	got := "nothing"
	if len(records) > 0 {
		got = fmt.Sprintf("%q", strings.Join(records[0], "\t"))
	}
	return fmt.Errorf("want the first row %q, a trace TSV of version %s, got %s: a trace of version 1 is written again with the row first", strings.Join(want, "\t"), Version, got)
}

// traceColumns finds the event, refuse and guard columns of header; refuse
// and guard are -1 when there is none.
func traceColumns(header []string) (event, refuse, guard int, err error) {
	event, refuse, guard = -1, -1, -1
	for i, h := range header {
		var col *int
		switch h {
		case TSVHeader:
			col = &event
		case RefuseHeader:
			col = &refuse
		case GuardHeader:
			col = &guard
		default:
			return 0, 0, 0, headerError(fmt.Sprintf("an unknown column %q", h))
		}
		if *col >= 0 {
			return 0, 0, 0, headerError(fmt.Sprintf("%q twice", h))
		}
		*col = i
	}
	if event < 0 {
		return 0, 0, 0, headerError(fmt.Sprintf("no %q", TSVHeader))
	}
	return event, refuse, guard, nil
}

// The marks of a guard cell (readGuard).
const (
	leafTrue   = 'T'
	leafFalse  = 'F'
	noConjunct = "-"
	endTaken   = lts.Tick
)

// guardSyntax is what a guard cell is, for the errors of readGuard.
const guardSyntax = `want steps separated by single spaces, each the edge taken, then those not taken, separated by ";": an edge "I=C", I its index and C its conjuncts separated by ",", each a T or an F per leaf, or "-" for none; an end edge taken "✓"`

// readGuard reads the guard cell of a row whose event is event: steps
// separated by single spaces (readStep). An empty cell is no values, nil;
// a row of no event has none.
func readGuard(event, cell string) ([]GuardStep, error) {
	if cell == "" {
		return nil, nil
	}
	if event == "" {
		return nil, fmt.Errorf("a %q of no event", GuardHeader)
	}
	var steps []GuardStep
	for _, word := range strings.Split(cell, " ") {
		step, err := readStep(word)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", cell, err)
		}
		steps = append(steps, step)
	}
	return steps, nil
}

// readStep reads a step of a guard cell: the edge taken, "✓" for an end
// edge, then the edges not taken, separated by ";" (readEdge).
func readStep(word string) (GuardStep, error) {
	parts := strings.Split(word, ";")
	var step GuardStep
	if parts[0] == endTaken {
		step.End = true
	} else {
		taken, err := readEdge(parts[0])
		if err != nil {
			return GuardStep{}, err
		}
		step.Taken = taken
	}
	for _, p := range parts[1:] {
		e, err := readEdge(p)
		if err != nil {
			return GuardStep{}, err
		}
		step.Untaken = append(step.Untaken, e)
	}
	return step, nil
}

// readEdge reads an edge of a step: "I=C", I its index and C its
// conjuncts separated by ",", each a T or an F per leaf, "-" for none.
func readEdge(text string) (EdgeGuard, error) {
	index, conjuncts, ok := strings.Cut(text, "=")
	i, err := strconv.Atoi(index)
	if !ok || err != nil || i < 0 {
		return EdgeGuard{}, fmt.Errorf("an edge %q: %s", text, guardSyntax)
	}
	e := EdgeGuard{Edge: i, Values: [][]bool{}}
	if conjuncts == noConjunct {
		return e, nil
	}
	for _, conj := range strings.Split(conjuncts, ",") {
		if conj == "" {
			return EdgeGuard{}, fmt.Errorf("a conjunct of no leaf: %s", guardSyntax)
		}
		leaves := make([]bool, 0, len(conj))
		for _, r := range conj {
			if r != leafTrue && r != leafFalse {
				return EdgeGuard{}, fmt.Errorf("a leaf %q, neither %c nor %c", r, leafTrue, leafFalse)
			}
			leaves = append(leaves, r == leafTrue)
		}
		e.Values = append(e.Values, leaves)
	}
	return e, nil
}

// writeGuard is steps as readGuard reads them.
func writeGuard(steps []GuardStep) string {
	words := make([]string, len(steps))
	for i, step := range steps {
		parts := []string{endTaken}
		if !step.End {
			parts[0] = writeEdge(step.Taken)
		}
		for _, e := range step.Untaken {
			parts = append(parts, writeEdge(e))
		}
		words[i] = strings.Join(parts, ";")
	}
	return strings.Join(words, " ")
}

// writeEdge is e as readEdge reads it.
func writeEdge(e EdgeGuard) string {
	if len(e.Values) == 0 {
		return fmt.Sprintf("%d=%s", e.Edge, noConjunct)
	}
	conjs := make([]string, len(e.Values))
	for j, leaves := range e.Values {
		var b strings.Builder
		for _, v := range leaves {
			if v {
				b.WriteRune(leafTrue)
			} else {
				b.WriteRune(leafFalse)
			}
		}
		conjs[j] = b.String()
	}
	return fmt.Sprintf("%d=%s", e.Edge, strings.Join(conjs, ","))
}

// headerError says what a header row is wanted, and what was got instead.
func headerError(got string) error {
	return fmt.Errorf("want a header row %q, optionally with %q and %q, got %s", TSVHeader, RefuseHeader, GuardHeader, got)
}

// refusedEvents splits a refuse field at single spaces.
func refusedEvents(field string) ([]string, error) {
	events := strings.Split(field, " ")
	for _, e := range events {
		if e == "" {
			return nil, fmt.Errorf("%q: want events separated by single spaces", field)
		}
		if e == core.Tau {
			return nil, fmt.Errorf("%q is internal and cannot be refused", core.Tau)
		}
		if err := RefusePseudo(e); err != nil {
			return nil, err
		}
	}
	return events, nil
}

// TraceListHeader is the only column of a trace list TSV.
const TraceListHeader = "path"

// ReadTraceFiles reads the trace list in r and, as ReadTrace reads it, the
// trace TSV at each path it lists, named by its path, in the list's order.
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

// ReadTraceFile reads, as ReadTrace reads it, the trace TSV at path, named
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
