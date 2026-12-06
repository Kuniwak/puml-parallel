package tracechk

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// WriteTrace writes t as ReadTSV reads it: the column "event", and
// "refuse" when t states a refusal, a refusal after an event on its row
// and every other one on a row of no event, written as CSV with a tab
// delimiter.
func WriteTrace(w io.Writer, t Trace) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	refusals := map[int][]string{}
	for _, r := range t.Refusals {
		refusals[r.After] = append(refusals[r.After], strings.Join(r.Events, " "))
	}
	var records [][]string
	if len(t.Refusals) == 0 {
		records = append(records, []string{TSVHeader})
		for _, e := range t.Events {
			records = append(records, []string{e})
		}
	} else {
		records = append(records, []string{TSVHeader, RefuseHeader})
		for _, r := range refusals[0] {
			records = append(records, []string{"", r})
		}
		for i, e := range t.Events {
			rs := refusals[i+1]
			first := ""
			if len(rs) > 0 {
				first, rs = rs[0], rs[1:]
			}
			records = append(records, []string{e, first})
			for _, r := range rs {
				records = append(records, []string{"", r})
			}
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

// WriteSingleColumnTSV writes fields as ReadSingleColumnTSV reads them: the
// single column header, a field per row, written as CSV with a tab
// delimiter, so a field holding a tab, a newline or a double quote is quoted.
func WriteSingleColumnTSV(w io.Writer, header string, fields []string) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	records := [][]string{{header}}
	for _, f := range fields {
		records = append(records, []string{f})
	}
	if err := cw.WriteAll(records); err != nil {
		return fmt.Errorf("tracechk.WriteSingleColumnTSV: %w", err)
	}
	return nil
}
