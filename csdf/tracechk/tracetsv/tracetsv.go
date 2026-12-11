// Package tracetsv reads a trace TSV of an earlier release, for its
// conversion to a trace JSON (docs/GLUE_COMMANDS.md, Migration).
package tracetsv

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// The first row of a trace TSV of version 2, the kind of the file and the
// version of its format, and the columns of its header.
const (
	Kind         = "csdf-trace"
	Version      = "2"
	eventHeader  = "event"
	refuseHeader = "refuse"
	guardHeader  = "guard"
)

// Read reads a trace TSV of version 2: a TSV whose first row is Kind and Version, and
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
// as the last; [*] is refused for it. A trace TSV of version 1 lacks the
// first row and starts with its header. The trace it returns has no name.
func Read(r io.Reader) (tracechk.Trace, error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	// The version row has a width of its own; the header's binds the rest.
	cr.FieldsPerRecord = -1

	records, err := cr.ReadAll()
	if err != nil {
		return tracechk.Trace{}, err
	}
	// A trace TSV of version 2 starts with the row of Kind and Version; one
	// of version 1 has none and starts with its header.
	first := 2
	if len(records) > 0 && records[0][0] == Kind {
		if err := versionOf(records); err != nil {
			return tracechk.Trace{}, err
		}
		records, first = records[1:], 3
	}
	if len(records) == 0 {
		return tracechk.Trace{}, headerError("nothing")
	}
	eventCol, refuseCol, guardCol, err := traceColumns(records[0])
	if err != nil {
		return tracechk.Trace{}, err
	}

	t := tracechk.Trace{Events: []string{}}
	if guardCol >= 0 {
		t.Guards = [][]tracechk.GuardStep{}
	}
	for i, record := range records[1:] {
		row := i + first
		if len(record) != len(records[0]) {
			return tracechk.Trace{}, fmt.Errorf("row %d: %d fields under a header of %d", row, len(record), len(records[0]))
		}
		event := record[eventCol]
		// A trace is what the environment sees, and it never sees tau.
		if event == core.Tau {
			return tracechk.Trace{}, fmt.Errorf("row %d: %q is internal and cannot appear in a trace", row, core.Tau)
		}
		if err := tracechk.RefusePseudo(event); err != nil {
			return tracechk.Trace{}, fmt.Errorf("row %d: %w", row, err)
		}
		if event != "" && tracechk.Ended(t.Events) {
			return tracechk.Trace{}, fmt.Errorf("row %d: nothing happens after %q, which may only end a trace", row, lts.Tick)
		}
		refused := ""
		if refuseCol >= 0 {
			refused = record[refuseCol]
		}
		if event == "" && refused == "" {
			return tracechk.Trace{}, fmt.Errorf("row %d: an empty %q needs a %q", row, eventHeader, refuseHeader)
		}
		if guardCol >= 0 {
			steps, err := readGuard(event, record[guardCol])
			if err != nil {
				return tracechk.Trace{}, fmt.Errorf("row %d: %w", row, err)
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
			return tracechk.Trace{}, fmt.Errorf("row %d: %w", row, err)
		}
		t.Refusals = append(t.Refusals, tracechk.Refusal{After: len(t.Events), Events: events})
	}
	return t, nil
}

// versionOf says why the first of records is not the row of kind and
// version, or nil.
func versionOf(records [][]string) error {
	want := []string{Kind, Version}
	if len(records) > 0 && slices.Equal(records[0], want) {
		return nil
	}
	got := "nothing"
	if len(records) > 0 {
		got = fmt.Sprintf("%q", strings.Join(records[0], "\t"))
	}
	return fmt.Errorf("want the first row %q, a trace TSV of version %s, got %s", strings.Join(want, "\t"), Version, got)
}

// traceColumns finds the event, refuse and guard columns of header; refuse
// and guard are -1 when there is none.
func traceColumns(header []string) (event, refuse, guard int, err error) {
	event, refuse, guard = -1, -1, -1
	for i, h := range header {
		var col *int
		switch h {
		case eventHeader:
			col = &event
		case refuseHeader:
			col = &refuse
		case guardHeader:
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
		return 0, 0, 0, headerError(fmt.Sprintf("no %q", eventHeader))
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
func readGuard(event, cell string) ([]tracechk.GuardStep, error) {
	if cell == "" {
		return nil, nil
	}
	if event == "" {
		return nil, fmt.Errorf("a %q of no event", guardHeader)
	}
	var steps []tracechk.GuardStep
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
func readStep(word string) (tracechk.GuardStep, error) {
	parts := strings.Split(word, ";")
	var step tracechk.GuardStep
	if parts[0] != endTaken {
		taken, err := readEdge(parts[0])
		if err != nil {
			return tracechk.GuardStep{}, err
		}
		step.Taken = &taken
	}
	for _, p := range parts[1:] {
		e, err := readEdge(p)
		if err != nil {
			return tracechk.GuardStep{}, err
		}
		step.Untaken = append(step.Untaken, e)
	}
	return step, nil
}

// readEdge reads an edge of a step: "I=C", I its index and C its
// conjuncts separated by ",", each a T or an F per leaf, "-" for none.
func readEdge(text string) (tracechk.EdgeGuard, error) {
	index, conjuncts, ok := strings.Cut(text, "=")
	i, err := strconv.Atoi(index)
	if !ok || err != nil || i < 0 {
		return tracechk.EdgeGuard{}, fmt.Errorf("an edge %q: %s", text, guardSyntax)
	}
	e := tracechk.EdgeGuard{Edge: i, Values: [][]*bool{}}
	if conjuncts == noConjunct {
		return e, nil
	}
	for _, conj := range strings.Split(conjuncts, ",") {
		if conj == "" {
			return tracechk.EdgeGuard{}, fmt.Errorf("a conjunct of no leaf: %s", guardSyntax)
		}
		leaves := make([]*bool, 0, len(conj))
		for _, r := range conj {
			if r != leafTrue && r != leafFalse {
				return tracechk.EdgeGuard{}, fmt.Errorf("a leaf %q, neither %c nor %c", r, leafTrue, leafFalse)
			}
			v := r == leafTrue
			leaves = append(leaves, &v)
		}
		e.Values = append(e.Values, leaves)
	}
	return e, nil
}

// headerError says what a header row is wanted, and what was got instead.
func headerError(got string) error {
	return fmt.Errorf("want a header row %q, optionally with %q and %q, got %s", eventHeader, refuseHeader, guardHeader, got)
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
		if err := tracechk.RefusePseudo(e); err != nil {
			return nil, err
		}
	}
	return events, nil
}
