package csdf

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ByteAt is the byte offset in line of the column col, counted in code
// points from 1.
func ByteAt(line string, col int) int {
	offset := 0
	for i := 1; i < col && offset < len(line); i++ {
		_, size := utf8.DecodeRuneInString(line[offset:])
		offset += size
	}
	return offset
}

// LabelSpan is where the label of an element begins, as the parser read it,
// and the line the element ends on, so that a tool writes the label again
// in place.
type LabelSpan struct {
	At      Pos
	EndLine int
}

// LabelSpanOf is the span of the label of e: a start edge's and an end
// edge's from its first segment, an edge's from its event, and a state
// variable's declaration's from its name; false when e is no such element
// or writes no label.
func LabelSpanOf(e Element) (LabelSpan, bool) {
	switch e := e.(type) {
	case *StartEdgeSyntax:
		return segmentsSpan(e.Segments, e.EndLine)
	case *EdgeSyntax:
		return LabelSpan{At: e.Event.Pos, EndLine: e.EndLine}, true
	case *EndEdgeSyntax:
		return segmentsSpan(e.Segments, e.EndLine)
	case *StateVarSyntax:
		return LabelSpan{At: e.NamePos, EndLine: e.EndLine}, true
	}
	return LabelSpan{}, false
}

// segmentsSpan is the span of a label of segments, from the first, to
// endLine; false when none is written.
func segmentsSpan(segments []SegmentSyntax, endLine int) (LabelSpan, bool) {
	if len(segments) == 0 {
		return LabelSpan{}, false
	}
	return LabelSpan{At: segments[0].Pos, EndLine: endLine}, true
}

// Rewrite writes label in lines where s begins, in place of the rest of its
// line, and blanks the lines after it up to s's EndLine, each line keeping
// the CR of a CRLF. A span lines do not hold is refused.
func (s LabelSpan) Rewrite(lines []string, label string) error {
	switch {
	case s.At.Line < 1:
		return errors.New("the label has no position")
	case s.At.Line > len(lines) || s.EndLine > len(lines):
		return fmt.Errorf("the label at line %d, to line %d, is past the %d lines", s.At.Line, s.EndLine, len(lines))
	case s.EndLine < s.At.Line:
		return fmt.Errorf("the label at line %d ends on line %d, before it", s.At.Line, s.EndLine)
	}
	line := lines[s.At.Line-1]
	body, cr := strings.CutSuffix(line, "\r")
	if s.At.Col < 1 || s.At.Col > utf8.RuneCountInString(body)+1 {
		return fmt.Errorf("line %d has no column %d", s.At.Line, s.At.Col)
	}
	lines[s.At.Line-1] = body[:ByteAt(body, s.At.Col)] + label + crIf(cr)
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
