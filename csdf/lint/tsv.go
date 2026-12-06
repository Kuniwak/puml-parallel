package lint

import (
	"io"

	"github.com/Kuniwak/puml-parallel/v14/lintreport"
)

// TSVHeader names the columns WriteTSV writes.
var TSVHeader = lintreport.TSVHeader

// WriteTSV writes the findings as a tab-separated table with a header row,
// as every linter does (lintreport.WriteTSV).
func WriteTSV(w io.Writer, findings []Finding) error {
	rows := make([]lintreport.Row, len(findings))
	for i, f := range findings {
		rows[i] = lintreport.Row{File: f.File, StartLine: f.StartLine, EndLine: f.EndLine, RuleID: f.RuleID, Severity: f.Severity, Message: f.Message}
	}
	return lintreport.WriteTSV(w, rows)
}
