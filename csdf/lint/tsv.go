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
	return lintreport.WriteTSV(w, Rows(findings))
}

// Rows are the rows of the findings, as every linter reports them
// (lintreport), each without its EdgeLine.
func Rows(findings []Finding) []lintreport.Row {
	rows := make([]lintreport.Row, len(findings))
	for i, f := range findings {
		rows[i] = f.Row
	}
	return rows
}
