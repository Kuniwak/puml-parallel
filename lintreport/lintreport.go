// Package lintreport is what the linters share of how they report: the
// severities of a finding and the table of findings they write, so that
// csdflint and pumllayoutsync read alike.
package lintreport

import (
	"encoding/csv"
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
