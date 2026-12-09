package csdf

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// ByteOffset is the byte offset in line of the column col, counted in code
// points from 1, the column just past its end included; a column the line
// does not hold is refused.
func ByteOffset(line string, col int) (int, error) {
	if col < 1 || col > utf8.RuneCountInString(line)+1 {
		return 0, fmt.Errorf("the line has no column %d", col)
	}
	offset := 0
	for i := 1; i < col; i++ {
		_, size := utf8.DecodeRuneInString(line[offset:])
		offset += size
	}
	return offset, nil
}

// Offset is the byte offset in text of at, its column counted in code
// points on its line without the CR of a CRLF (ByteOffset); a position
// text does not hold is refused.
func Offset(text string, at cst.Pos) (int, error) {
	off := 0
	for l := 1; l < at.Line; l++ {
		i := strings.IndexByte(text[off:], '\n')
		if i < 0 {
			return 0, fmt.Errorf("the text has no line %d", at.Line)
		}
		off += i + 1
	}
	line, _, _ := strings.Cut(text[off:], "\n")
	col, err := ByteOffset(strings.TrimSuffix(line, "\r"), at.Col)
	if err != nil {
		return 0, fmt.Errorf("line %d: %w", at.Line, err)
	}
	return off + col, nil
}

// Span is a text written from a position, as the parser read it, to the
// end of a line, so that a tool writes the text again in place: the label
// of an element to the line the element ends on, or a directive.
type Span struct {
	At      cst.Pos
	EndLine int
}

// SpanOf is the span of what e writes for a tool to write again: a state
// variable's declaration from its name, and the label of an element that
// holds one (LabelOf) from its event for an edge or a constrain, else from
// its first segment; nil when e writes no label, and false when e is
// neither.
func SpanOf(e cst.Element) (*Span, bool) {
	switch e := e.(type) {
	case *cst.StateVarSyntax:
		return &Span{At: e.NamePos, EndLine: e.EndLine}, true
	case *cst.EdgeSyntax:
		return &Span{At: e.Event.Pos, EndLine: e.EndLine}, true
	case *cst.ConstrainSyntax:
		return &Span{At: e.Event.Pos, EndLine: e.EndLine}, true
	}
	l, ok := cst.LabelOf(e)
	if !ok {
		return nil, false
	}
	if len(l.Segments) == 0 {
		return nil, true
	}
	return &Span{At: l.Segments[0].Pos, EndLine: l.EndLine}, true
}

// Rewrite writes text in lines where s begins, in place of the rest of its
// line, and blanks the lines after it up to s's EndLine, each line keeping
// the CR of a CRLF. A span lines do not hold is refused.
func (s Span) Rewrite(lines []string, text string) error {
	switch {
	case s.At.Line < 1:
		return errors.New("the text has no position")
	case s.At.Line > len(lines) || s.EndLine > len(lines):
		return fmt.Errorf("the text at line %d, to line %d, is past the %d lines", s.At.Line, s.EndLine, len(lines))
	case s.EndLine < s.At.Line:
		return fmt.Errorf("the text at line %d ends on line %d, before it", s.At.Line, s.EndLine)
	}
	body, cr := strings.CutSuffix(lines[s.At.Line-1], "\r")
	at, err := ByteOffset(body, s.At.Col)
	if err != nil {
		return fmt.Errorf("line %d: %w", s.At.Line, err)
	}
	lines[s.At.Line-1] = body[:at] + text + crIf(cr)
	for i := s.At.Line; i < s.EndLine; i++ {
		lines[i] = blanked(lines[i])
	}
	return nil
}

// blanked is line with nothing written on it, keeping the CR of a CRLF.
func blanked(line string) string {
	_, cr := strings.CutSuffix(line, "\r")
	return crIf(cr)
}

// crIf is a CR when cr, else "".
func crIf(cr bool) string {
	if cr {
		return "\r"
	}
	return ""
}

// endLine matches an @enduml line.
var endLine = regexp.MustCompile(`(?m)^[ \t]*@enduml`)

// EndLine is the byte offset in text of its last @enduml line and the
// newline that line ends with, "\r\n" for a CRLF and "\n" otherwise: where
// a line is added before @enduml so that no other line moves. Text with no
// @enduml line is refused.
func EndLine(text string) (at int, newline string, err error) {
	ms := endLine.FindAllStringIndex(text, -1)
	if len(ms) == 0 {
		return 0, "", errors.New("csdf.EndLine: the diagram has no @enduml line")
	}
	at = ms[len(ms)-1][0]
	newline = "\n"
	if i := strings.IndexByte(text[at:], '\n'); i > 0 && text[at+i-1] == '\r' {
		newline = "\r\n"
	}
	return at, newline, nil
}

// LineEnd is the byte offset in text of the end of its line line, before
// the CR of a CRLF, and the newline the line ends with, "\r\n" for a CRLF
// and "\n" otherwise: where a line is added after it so that no other line
// moves. A line text does not hold is refused.
func LineEnd(text string, line int) (at int, newline string, err error) {
	start, err := Offset(text, cst.Pos{Line: line, Col: 1})
	if err != nil {
		return 0, "", err
	}
	at = len(text)
	if i := strings.IndexByte(text[start:], '\n'); i >= 0 {
		at = start + i
	}
	newline = "\n"
	if at > start && text[at-1] == '\r' {
		at, newline = at-1, "\r\n"
	}
	return at, newline, nil
}
