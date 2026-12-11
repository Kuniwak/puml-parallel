// Package tracetsv reads a trace TSV of an earlier release, for its
// conversion to a trace JSON (docs/GLUE_COMMANDS.md, Migration).
package tracetsv

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strings"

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
// guard cell is dropped, a trace recording events alone (#552), and
// dropped says whether one was not empty. ✓
// (lts.Tick) is termination: it may be refused, and may be an event only
// as the last; [*] is refused for it. A trace TSV of version 1 lacks the
// first row and starts with its header. The trace it returns has no name.
func Read(r io.Reader) (t tracechk.Trace, dropped bool, err error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	// The version row has a width of its own; the header's binds the rest.
	cr.FieldsPerRecord = -1

	records, err := cr.ReadAll()
	if err != nil {
		return tracechk.Trace{}, false, err
	}
	// A trace TSV of version 2 starts with the row of Kind and Version; one
	// of version 1 has none and starts with its header.
	first := 2
	if len(records) > 0 && records[0][0] == Kind {
		if err := versionOf(records); err != nil {
			return tracechk.Trace{}, false, err
		}
		records, first = records[1:], 3
	}
	if len(records) == 0 {
		return tracechk.Trace{}, false, headerError("nothing")
	}
	eventCol, refuseCol, guardCol, err := traceColumns(records[0])
	if err != nil {
		return tracechk.Trace{}, false, err
	}

	t = tracechk.Trace{Events: []string{}}
	for i, record := range records[1:] {
		row := i + first
		if len(record) != len(records[0]) {
			return tracechk.Trace{}, false, fmt.Errorf("row %d: %d fields under a header of %d", row, len(record), len(records[0]))
		}
		event := record[eventCol]
		refused := ""
		if refuseCol >= 0 {
			refused = record[refuseCol]
		}
		if event == "" && refused == "" {
			return tracechk.Trace{}, false, fmt.Errorf("row %d: an empty %q needs a %q", row, eventHeader, refuseHeader)
		}
		dropped = dropped || guardCol >= 0 && record[guardCol] != ""
		if event != "" {
			t.Events = append(t.Events, event)
		}
		if refused == "" {
			continue
		}
		events, err := refusedEvents(refused)
		if err != nil {
			return tracechk.Trace{}, false, fmt.Errorf("row %d: %w", row, err)
		}
		t.Refusals = append(t.Refusals, tracechk.Refusal{After: len(t.Events), Events: events})
	}
	if err := tracechk.Validate(t); err != nil {
		return tracechk.Trace{}, false, err
	}
	return t, dropped, nil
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

// headerError says what a header row is wanted, and what was got instead.
func headerError(got string) error {
	return fmt.Errorf("want a header row %q, optionally with %q and %q, got %s", eventHeader, refuseHeader, guardHeader, got)
}

// refusedEvents splits a refuse field at single spaces; tracechk.Validate
// judges the events.
func refusedEvents(field string) ([]string, error) {
	events := strings.Split(field, " ")
	for _, e := range events {
		if e == "" {
			return nil, fmt.Errorf("%q: want events separated by single spaces", field)
		}
	}
	return events, nil
}
