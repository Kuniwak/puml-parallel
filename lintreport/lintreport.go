// Package lintreport is what the linters share of how they report: the
// severities of a finding and the table of findings they write, so that
// csdflint and pumllayoutsync read alike.
package lintreport

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
)

// Severity says how sure a finding is, and so what a reader owes it.
type Severity string

const (
	// SeverityError is a finding that is definitely wrong.
	SeverityError Severity = "ERROR"
	// SeverityWarn is a finding that is probably not what the author meant.
	SeverityWarn Severity = "WARN"
	// SeverityHint is a finding that is suspicious but may well be intended.
	SeverityHint Severity = "HINT"
	// SeverityStyleProblem is a finding about how the source is written rather
	// than about what it means.
	SeverityStyleProblem Severity = "STYLE_PROBLEM"
)

// Row is a finding as the table writes it: the span of the file it is
// about, its rule, its severity and its message.
type Row struct {
	File      string
	StartLine int
	EndLine   int
	RuleID    string
	Severity  Severity
	Message   string
}

// TSVHeader names the columns WriteTSV writes.
var TSVHeader = []string{"file", "start_line", "end_line", "rule", "severity", "message"}

// WriteTSV writes the rows as a tab-separated table with a header row. The
// header is there because a finding is read as a prompt as often as it is read
// by a script, and a column of bare numbers says nothing on its own.
func WriteTSV(w io.Writer, rows []Row) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'

	if err := cw.Write(TSVHeader); err != nil {
		return fmt.Errorf("lintreport.WriteTSV: cannot write the header: %w", err)
	}
	for _, r := range rows {
		record := []string{r.File, strconv.Itoa(r.StartLine), strconv.Itoa(r.EndLine), r.RuleID, string(r.Severity), r.Message}
		if err := cw.Write(record); err != nil {
			return fmt.Errorf("lintreport.WriteTSV: cannot write a finding: %w", err)
		}
	}

	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("lintreport.WriteTSV: cannot write: %w", err)
	}
	return nil
}

// severities are the severities a row may have, in the order they are named.
var severities = []Severity{SeverityError, SeverityWarn, SeverityHint, SeverityStyleProblem}

// ReadTSV reads the rows of a table WriteTSV wrote; a table of another
// header, or a row of a column that is not as Row says, is refused.
func ReadTSV(r io.Reader) ([]Row, error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	header, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("lintreport.ReadTSV: no header")
	}
	if err != nil {
		return nil, fmt.Errorf("lintreport.ReadTSV: %w", err)
	}
	if !slices.Equal(header, TSVHeader) {
		return nil, fmt.Errorf("lintreport.ReadTSV: the header is %q, not %q", header, TSVHeader)
	}
	var rows []Row
	for {
		record, err := cr.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("lintreport.ReadTSV: %w", err)
		}
		line, _ := cr.FieldPos(0)
		row, err := rowOf(record)
		if err != nil {
			return nil, fmt.Errorf("lintreport.ReadTSV: line %d: %w", line, err)
		}
		rows = append(rows, row)
	}
}

// rowOf is the row of a record of the columns TSVHeader names.
func rowOf(record []string) (Row, error) {
	start, err := strconv.Atoi(record[1])
	if err != nil {
		return Row{}, fmt.Errorf("the start_line %q is no number", record[1])
	}
	end, err := strconv.Atoi(record[2])
	if err != nil {
		return Row{}, fmt.Errorf("the end_line %q is no number", record[2])
	}
	severity := Severity(record[4])
	if !slices.Contains(severities, severity) {
		return Row{}, fmt.Errorf("the severity %q is none of ERROR, WARN, HINT and STYLE_PROBLEM", record[4])
	}
	return Row{File: record[0], StartLine: start, EndLine: end, RuleID: record[3], Severity: severity, Message: record[5]}, nil
}

// RuleSummary is what the catalog of a linter's rules says of one.
type RuleSummary struct {
	ID, Description string
}

// WriteCatalog writes one line "ID: Description" per rule, each after
// indent.
func WriteCatalog(w io.Writer, indent string, rules []RuleSummary) error {
	for _, rule := range rules {
		if _, err := fmt.Fprintf(w, "%s%s: %s\n", indent, rule.ID, rule.Description); err != nil {
			return fmt.Errorf("lintreport.WriteCatalog: %w", err)
		}
	}
	return nil
}

// HasError reports whether any row is definitely wrong, which is what makes
// a run fail.
func HasError(rows []Row) bool {
	return slices.ContainsFunc(rows, func(r Row) bool { return r.Severity == SeverityError })
}
