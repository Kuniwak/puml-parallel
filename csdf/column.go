package csdf

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// byteAt is the byte offset in line of the column col, counted in code
// points from 1: 0 for a column before the first, and the length of line
// for one past its end.
func byteAt(line string, col int) int {
	offset := 0
	for i := 1; i < col && offset < len(line); i++ {
		_, size := utf8.DecodeRuneInString(line[offset:])
		offset += size
	}
	return offset
}

// Span is a text written from a position, as the parser read it, to the
// end of a line, so that a tool writes the text again in place: the label
// of an element to the line the element ends on, or a directive.
type Span struct {
	At      Pos
	EndLine int
}

// SpanOf is the span of what e writes for a tool to write again: a state
// variable's declaration from its name, and the label of an element that
// holds one (LabelOf) from its event, when its event has a position, else
// from its first segment; nil when e writes no label, and false when e is
// neither.
func SpanOf(e Element) (*Span, bool) {
	switch e := e.(type) {
	case *StateVarSyntax:
		return &Span{At: e.NamePos, EndLine: e.EndLine}, true
	case *EdgeSyntax:
		return &Span{At: e.Event.Pos, EndLine: e.EndLine}, true
	case *ConstrainSyntax:
		return &Span{At: e.Event.Pos, EndLine: e.EndLine}, true
	}
	l, ok := LabelOf(e)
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
	line := lines[s.At.Line-1]
	body, cr := strings.CutSuffix(line, "\r")
	if s.At.Col < 1 || s.At.Col > utf8.RuneCountInString(body)+1 {
		return fmt.Errorf("line %d has no column %d", s.At.Line, s.At.Col)
	}
	lines[s.At.Line-1] = body[:byteAt(body, s.At.Col)] + text + crIf(cr)
	for i := s.At.Line; i < s.EndLine; i++ {
		_, cr := strings.CutSuffix(lines[i], "\r")
		lines[i] = crIf(cr)
	}
	return nil
}

// crIf is a CR when cr, else "".
func crIf(cr bool) string {
	if cr {
		return "\r"
	}
	return ""
}
