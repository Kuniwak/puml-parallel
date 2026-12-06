package lintreport

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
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

func TestReadTSVReadsTheRowsWriteTSVWrote(t *testing.T) {
	tests := map[string][]Row{
		"no row": nil,
		"rows, one quoted": {
			{File: "a.puml", StartLine: 2, EndLine: 3, RuleID: "r", Severity: SeverityError, Message: "plain"},
			{File: "", StartLine: 0, EndLine: 0, RuleID: "s", Severity: SeverityStyleProblem, Message: "a\ttab and a \"quote\""},
		},
	}
	for name, rows := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer
			if err := WriteTSV(&buf, rows); err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := ReadTSV(&buf)

			// Assert
			if err != nil {
				t.Fatalf("ReadTSV() error = %v", err)
			}
			if diff := cmp.Diff(rows, got); diff != "" {
				t.Errorf("rows mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReadTSVRefuses(t *testing.T) {
	const header = "file\tstart_line\tend_line\trule\tseverity\tmessage\n"
	tests := map[string]struct{ tsv, want string }{
		"no header":            {tsv: "", want: "lintreport.ReadTSV: no header"},
		"another header":       {tsv: "file\tline\n", want: `lintreport.ReadTSV: the header is ["file" "line"], not ["file" "start_line" "end_line" "rule" "severity" "message"]`},
		"a row short a column": {tsv: header + "a\t1\t1\tr\tERROR\n", want: "lintreport.ReadTSV: record on line 2: wrong number of fields"},
		"a line of no number":  {tsv: header + "a\tone\t1\tr\tERROR\tm\n", want: `lintreport.ReadTSV: line 2: the start_line "one" is no number`},
		"an end of no number":  {tsv: header + "a\t1\tx\tr\tERROR\tm\n", want: `lintreport.ReadTSV: line 2: the end_line "x" is no number`},
		"a severity unknown":   {tsv: header + "a\t1\t1\tr\tFATAL\tm\n", want: `lintreport.ReadTSV: line 2: the severity "FATAL" is none of ERROR, WARN, HINT and STYLE_PROBLEM`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ReadTSV(strings.NewReader(tt.tsv))

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
