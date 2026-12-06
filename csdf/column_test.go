package csdf

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestLabelSpanOfIsWhereTheParserReadTheLabelBeginToTheLineTheElementEndsOn(t *testing.T) {
	tests := map[string]struct {
		line   string
		want   LabelSpan
		wantOK bool
	}{
		"a start edge":             {line: "[*] --> s : $n' is zero", want: LabelSpan{At: Pos{Line: 4, Col: 13}, EndLine: 4}, wantOK: true},
		"a start edge of no label": {line: "[*] --> s", wantOK: false},
		"an edge":                  {line: "s --> s : go ; ; $n' is $n", want: LabelSpan{At: Pos{Line: 4, Col: 11}, EndLine: 4}, wantOK: true},
		"an end edge":              {line: "s --> [*] : $n is zero", want: LabelSpan{At: Pos{Line: 4, Col: 13}, EndLine: 4}, wantOK: true},
		"a declaration":            {line: "s : m ; Nat", want: LabelSpan{At: Pos{Line: 4, Col: 5}, EndLine: 4}, wantOK: true},
		"a declaration running on": {line: "s : m /' a\nb '/ ; Nat", want: LabelSpan{At: Pos{Line: 4, Col: 5}, EndLine: 5}, wantOK: true},
		"an element of no label":   {line: "note as n\n  x\nend note", wantOK: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := ParseStep2("", "@startuml\nstate \"s\" as s\ns : n ; Nat\n"+tt.line+"\n@enduml\n")
			if err != nil {
				t.Fatalf("Setup: ParseStep2 error = %v", err)
			}

			// Execute
			got, ok := LabelSpanOf(tree.Body[2])

			// Assert
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("span mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLabelSpanRewriteWritesTheLabelInPlaceOfTheRestOfItsLines(t *testing.T) {
	tests := map[string]struct {
		source string
		span   LabelSpan
		want   string
	}{
		"a line":                      {source: "a : x\nb", span: LabelSpan{At: Pos{Line: 1, Col: 5}, EndLine: 1}, want: "a : L\nb"},
		"a line of CRLF":              {source: "a : x\r\nb\r\n", span: LabelSpan{At: Pos{Line: 1, Col: 5}, EndLine: 1}, want: "a : L\r\nb\r\n"},
		"lines run on to, blanked":    {source: "a : x /' c\r\nd '/\r\nb", span: LabelSpan{At: Pos{Line: 1, Col: 5}, EndLine: 2}, want: "a : L\r\n\r\nb"},
		"a column after a code point": {source: "é : x\nb", span: LabelSpan{At: Pos{Line: 1, Col: 5}, EndLine: 1}, want: "é : L\nb"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			lines := strings.Split(tt.source, "\n")

			// Execute
			err := tt.span.Rewrite(lines, "L")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(lines, "\n"); got != tt.want {
				t.Errorf("lines = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLabelSpanRewriteRefusesASpanTheLinesDoNotHold(t *testing.T) {
	tests := map[string]struct {
		span LabelSpan
		want string
	}{
		"no position":            {span: LabelSpan{EndLine: 1}, want: "the label has no position"},
		"a line past the last":   {span: LabelSpan{At: Pos{Line: 3, Col: 1}, EndLine: 3}, want: "the label at line 3, to line 3, is past the 2 lines"},
		"an end before its line": {span: LabelSpan{At: Pos{Line: 2, Col: 1}, EndLine: 1}, want: "the label at line 2 ends on line 1, before it"},
		"a column past the line": {span: LabelSpan{At: Pos{Line: 1, Col: 7}, EndLine: 1}, want: "line 1 has no column 7"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			lines := []string{"a : x", "b"}

			// Execute
			err := tt.span.Rewrite(lines, "L")

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
