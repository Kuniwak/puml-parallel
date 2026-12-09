package csdf

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/google/go-cmp/cmp"
)

func TestSpanOfIsWhereTheParserReadTheLabelOrTheDeclarationBeginToTheLineItEndsOn(t *testing.T) {
	tests := map[string]struct {
		line   string
		want   *Span
		wantOK bool
	}{
		"a start edge":                 {line: "[*] --> s : $n' is zero", want: &Span{At: cst.Pos{Line: 4, Col: 13}, EndLine: 4}, wantOK: true},
		"a start edge of no label":     {line: "[*] --> s", want: nil, wantOK: true},
		"an edge, from its event":      {line: "s --> s : go ; ; $n' is $n", want: &Span{At: cst.Pos{Line: 4, Col: 11}, EndLine: 4}, wantOK: true},
		"an end edge":                  {line: "s --> [*] : $n is zero", want: &Span{At: cst.Pos{Line: 4, Col: 13}, EndLine: 4}, wantOK: true},
		"an end edge of no label":      {line: "s --> [*]", want: nil, wantOK: true},
		"a declaration, from its name": {line: "s : m ; Nat", want: &Span{At: cst.Pos{Line: 4, Col: 5}, EndLine: 4}, wantOK: true},
		"a declaration running on":     {line: "s : m /' a\nb '/ ; Nat", want: &Span{At: cst.Pos{Line: 4, Col: 5}, EndLine: 5}, wantOK: true},
		"an element of no label":       {line: "note as n\n  x\nend note", want: nil, wantOK: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := ParseStep2("", strings.NewReader("@startuml\nstate \"s\" as s\ns : n ; Nat\n"+tt.line+"\n@enduml\n"))
			if err != nil {
				t.Fatalf("Setup: ParseStep2 error = %v", err)
			}

			// Execute
			got, ok := SpanOf(tree.Body[2])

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

func TestSpanRewriteWritesTheTextInPlaceOfTheRestOfItsLines(t *testing.T) {
	tests := map[string]struct {
		source string
		span   Span
		want   string
	}{
		"a line":                      {source: "a : x\nb", span: Span{At: cst.Pos{Line: 1, Col: 5}, EndLine: 1}, want: "a : L\nb"},
		"a line of CRLF":              {source: "a : x\r\nb\r\n", span: Span{At: cst.Pos{Line: 1, Col: 5}, EndLine: 1}, want: "a : L\r\nb\r\n"},
		"lines run on to, blanked":    {source: "a : x /' c\r\nd '/\r\nb", span: Span{At: cst.Pos{Line: 1, Col: 5}, EndLine: 2}, want: "a : L\r\n\r\nb"},
		"a column after a code point": {source: "é : x\nb", span: Span{At: cst.Pos{Line: 1, Col: 5}, EndLine: 1}, want: "é : L\nb"},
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

func TestSpanRewriteRefusesASpanTheLinesDoNotHold(t *testing.T) {
	tests := map[string]struct {
		span Span
		want string
	}{
		"no position":            {span: Span{EndLine: 1}, want: "the text has no position"},
		"a line past the last":   {span: Span{At: cst.Pos{Line: 3, Col: 1}, EndLine: 3}, want: "the text at line 3, to line 3, is past the 2 lines"},
		"an end before its line": {span: Span{At: cst.Pos{Line: 2, Col: 1}, EndLine: 1}, want: "the text at line 2 ends on line 1, before it"},
		"a column past the line": {span: Span{At: cst.Pos{Line: 1, Col: 7}, EndLine: 1}, want: "line 1: the line has no column 7"},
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

func TestByteOffsetIsTheOffsetOfAColumnCountedInCodePoints(t *testing.T) {
	tests := map[string]struct {
		col  int
		want int
	}{
		"the first column":   {col: 1, want: 0},
		"after a code point": {col: 2, want: 2},
		"just past the end":  {col: 4, want: 4},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := ByteOffset("éab", tt.col)

			// Assert
			if err != nil || got != tt.want {
				t.Errorf("ByteOffset(%q, %d) = %d, %v, want %d", "éab", tt.col, got, err, tt.want)
			}
		})
	}
}

func TestByteOffsetRefusesAColumnTheLineDoesNotHold(t *testing.T) {
	tests := map[string]int{"before the first column": 0, "past the end": 5}
	for name, col := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ByteOffset("éab", col)

			// Assert
			if want := fmt.Sprintf("the line has no column %d", col); err == nil || err.Error() != want {
				t.Errorf("err = %v, want %q", err, want)
			}
		})
	}
}

func TestOffsetIsTheByteOffsetOfAPositionInAText(t *testing.T) {
	tests := map[string]struct {
		at   cst.Pos
		want int
	}{
		"the first line":                {at: cst.Pos{Line: 1, Col: 2}, want: 1},
		"a later line, after a CRLF":    {at: cst.Pos{Line: 2, Col: 2}, want: 6},
		"just past the end of the line": {at: cst.Pos{Line: 2, Col: 3}, want: 7},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Offset("ab\r\néc", tt.at)

			// Assert
			if err != nil || got != tt.want {
				t.Errorf("Offset(%v) = %d, %v, want %d", tt.at, got, err, tt.want)
			}
		})
	}
}

func TestOffsetRefusesAPositionTheTextDoesNotHold(t *testing.T) {
	tests := map[string]struct {
		at   cst.Pos
		want string
	}{
		"a line past the last":         {at: cst.Pos{Line: 3, Col: 1}, want: "the text has no line 3"},
		"a column at the CR of a CRLF": {at: cst.Pos{Line: 1, Col: 4}, want: "line 1: the line has no column 4"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Offset("ab\r\néc", tt.at)

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestEndLineIsTheLastAtEndumlLineAndItsNewline(t *testing.T) {
	tests := map[string]struct {
		text        string
		wantAt      int
		wantNewline string
		wantErr     bool
	}{
		"an LF diagram (representative value)": {text: "@startuml\n@enduml\n", wantAt: 10, wantNewline: "\n"},
		"a CRLF diagram (boundary value)":      {text: "@startuml\r\n@enduml\r\n", wantAt: 11, wantNewline: "\r\n"},
		"an indented @enduml, a mention in a comment before it (boundary value)": {
			text: "@startuml\n' ends at @enduml\n  @enduml\n", wantAt: 28, wantNewline: "\n",
		},
		"no @enduml line, refused (boundary value)": {text: "@startuml\n' @enduml\n", wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			at, newline, err := EndLine(tt.text)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want one: %v", err, tt.wantErr)
			}
			if !tt.wantErr && (at != tt.wantAt || newline != tt.wantNewline) {
				t.Errorf("got %d, %q; want %d, %q", at, newline, tt.wantAt, tt.wantNewline)
			}
		})
	}
}

func TestLineEndIsTheEndOfALineAndItsNewline(t *testing.T) {
	tests := map[string]struct {
		text        string
		line        int
		wantAt      int
		wantNewline string
		wantErr     bool
	}{
		"an LF line (representative value)":      {text: "@startuml\n@enduml\n", line: 1, wantAt: 9, wantNewline: "\n"},
		"a CRLF line, before its CR (boundary)":  {text: "@startuml\r\n@enduml\r\n", line: 1, wantAt: 9, wantNewline: "\r\n"},
		"a last line with no newline (boundary)": {text: "@startuml\n@enduml", line: 2, wantAt: 17, wantNewline: "\n"},
		"a line the text does not hold, refused": {text: "@startuml\n", line: 5, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			at, newline, err := LineEnd(tt.text, tt.line)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want one: %v", err, tt.wantErr)
			}
			if !tt.wantErr && (at != tt.wantAt || newline != tt.wantNewline) {
				t.Errorf("got %d, %q; want %d, %q", at, newline, tt.wantAt, tt.wantNewline)
			}
		})
	}
}
