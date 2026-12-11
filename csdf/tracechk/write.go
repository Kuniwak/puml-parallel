package tracechk

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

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
