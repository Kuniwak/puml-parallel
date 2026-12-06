package lintreport

import (
	"bytes"
	"testing"
)

func TestWriteTSVWritesAHeaderAndARowAFindingQuotingWhatATabWouldBreak(t *testing.T) {
	// Setup
	var buf bytes.Buffer
	rows := []Row{
		{File: "a.puml", StartLine: 2, EndLine: 3, RuleID: "r", Severity: SeverityError, Message: "plain"},
		{File: "", StartLine: 0, EndLine: 0, RuleID: "s", Severity: SeverityHint, Message: "a\ttab and a \"quote\""},
	}

	// Execute
	err := WriteTSV(&buf, rows)

	// Assert
	if err != nil {
		t.Fatalf("WriteTSV() error = %v", err)
	}
	want := "file\tstart_line\tend_line\trule\tseverity\tmessage\n" +
		"a.puml\t2\t3\tr\tERROR\tplain\n" +
		"\t0\t0\ts\tHINT\t\"a\ttab and a \"\"quote\"\"\"\n"
	if got := buf.String(); got != want {
		t.Errorf("WriteTSV() wrote %q, want %q", got, want)
	}
}

func TestWriteCatalogWritesARuleALineAfterTheIndent(t *testing.T) {
	// Setup
	var buf bytes.Buffer

	// Execute
	err := WriteCatalog(&buf, "  ", []RuleSummary{{ID: "a", Description: "does A"}, {ID: "b", Description: "does B"}})

	// Assert
	if err != nil {
		t.Fatalf("WriteCatalog() error = %v", err)
	}
	if got, want := buf.String(), "  a: does A\n  b: does B\n"; got != want {
		t.Errorf("WriteCatalog() wrote %q, want %q", got, want)
	}
}

func TestHasErrorTellsWhetherARowIsAnError(t *testing.T) {
	tests := map[string]struct {
		rows []Row
		want bool
	}{
		"no rows":                 {rows: nil, want: false},
		"rows of no error":        {rows: []Row{{Severity: SeverityWarn}, {Severity: SeverityHint}, {Severity: SeverityStyleProblem}}, want: false},
		"an error among the rows": {rows: []Row{{Severity: SeverityHint}, {Severity: SeverityError}}, want: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := HasError(tt.rows)

			// Assert
			if got != tt.want {
				t.Errorf("HasError() = %v, want %v", got, tt.want)
			}
		})
	}
}
