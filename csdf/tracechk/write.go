package tracechk

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// WriteTrace writes t as ReadTSV reads it: the row of Kind and Version,
// then the column "event", "refuse" when t states a refusal and "guard"
// when it gives guards, one per event, a refusal after an event on its row and every
// other one on a row of no event, written as CSV with a tab delimiter.
func WriteTrace(w io.Writer, t Trace) error {
	if t.Guards != nil && len(t.Guards) != len(t.Events) {
		return fmt.Errorf("tracechk.WriteTrace: %d guards for %d events: give one per event", len(t.Guards), len(t.Events))
	}
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	refusals := map[int][]string{}
	for _, r := range t.Refusals {
		refusals[r.After] = append(refusals[r.After], strings.Join(r.Events, " "))
	}
	refuse, guard := len(t.Refusals) > 0, t.Guards != nil
	row := func(event, refused, guards string) []string {
		r := []string{event}
		if refuse {
			r = append(r, refused)
		}
		if guard {
			r = append(r, guards)
		}
		return r
	}
	records := [][]string{{Kind, Version}, row(TSVHeader, RefuseHeader, GuardHeader)}
	for _, r := range refusals[0] {
		records = append(records, row("", r, ""))
	}
	for i, e := range t.Events {
		rs := refusals[i+1]
		first := ""
		if len(rs) > 0 {
			first, rs = rs[0], rs[1:]
		}
		guards := ""
		if guard {
			guards = writeGuard(t.Guards[i])
		}
		records = append(records, row(e, first, guards))
		for _, r := range rs {
			records = append(records, row("", r, ""))
		}
	}
	if err := cw.WriteAll(records); err != nil {
		return fmt.Errorf("tracechk.WriteTrace: %w", err)
	}
	return nil
}

// WriteTraceListTSV writes paths as ReadTraceListTSV reads them: the
// column "path", a path per row, written as CSV with a tab delimiter.
func WriteTraceListTSV(w io.Writer, paths []string) error {
	if err := WriteSingleColumnTSV(w, TraceListHeader, paths); err != nil {
		return fmt.Errorf("tracechk.WriteTraceListTSV: %w", err)
	}
	return nil
}

// SingleColumnWriter writes a TSV ReadSingleColumnTSV reads, a field at a
// time as it is given: the single column header before the first field or
// at Flush, whichever comes first, then a field per row, written as CSV with
// a tab delimiter. Each row is flushed as it is written, so a reader sees it
// at once and a failed write is returned by the Write that made it.
type SingleColumnWriter struct {
	cw      *csv.Writer
	header  string
	started bool
}

// NewSingleColumnWriter is a SingleColumnWriter of the column header to w.
func NewSingleColumnWriter(w io.Writer, header string) *SingleColumnWriter {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	return &SingleColumnWriter{cw: cw, header: header}
}

// NewTraceListWriter is a SingleColumnWriter of a trace list, as
// ReadTraceListTSV reads it: the column "path", a path per row.
func NewTraceListWriter(w io.Writer) *SingleColumnWriter {
	return NewSingleColumnWriter(w, TraceListHeader)
}

// Write writes field on a row of its own, after the header if it is the
// first.
func (s *SingleColumnWriter) Write(field string) error {
	if err := s.write(field); err != nil {
		return fmt.Errorf("tracechk.SingleColumnWriter.Write: %w", err)
	}
	return nil
}

// Flush writes the header if no field was written, so that a TSV of no field
// is still read as one.
func (s *SingleColumnWriter) Flush() error {
	if err := s.writeHeader(); err != nil {
		return fmt.Errorf("tracechk.SingleColumnWriter.Flush: %w", err)
	}
	return nil
}

func (s *SingleColumnWriter) write(field string) error {
	if err := s.writeHeader(); err != nil {
		return err
	}
	return s.writeRow(field)
}

func (s *SingleColumnWriter) writeHeader() error {
	if s.started {
		return nil
	}
	s.started = true
	return s.writeRow(s.header)
}

func (s *SingleColumnWriter) writeRow(field string) error {
	if err := s.cw.Write([]string{field}); err != nil {
		return err
	}
	s.cw.Flush()
	return s.cw.Error()
}

// WriteSingleColumnTSV writes fields as ReadSingleColumnTSV reads them: the
// single column header, a field per row, written as CSV with a tab
// delimiter, so a field holding a tab, a newline or a double quote is quoted.
func WriteSingleColumnTSV(w io.Writer, header string, fields []string) error {
	sw := NewSingleColumnWriter(w, header)
	for _, f := range fields {
		if err := sw.Write(f); err != nil {
			return fmt.Errorf("tracechk.WriteSingleColumnTSV: %w", err)
		}
	}
	if err := sw.Flush(); err != nil {
		return fmt.Errorf("tracechk.WriteSingleColumnTSV: %w", err)
	}
	return nil
}

// ValidRefuseEvent says why event cannot be listed in a refuse cell, which
// separates its events with single spaces; nil when it can.
func ValidRefuseEvent(event string) error {
	if strings.Contains(event, " ") {
		return fmt.Errorf("%q holds a space, which a refuse cell separates its events with: give an element without one", event)
	}
	return nil
}
