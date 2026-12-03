package csdf

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Switch is source, a diagram declaring representations, in the
// representation name alone (docs/REPRESENTATIONS.md, csdfswitch): each label
// with clauses holds the event and the segment of name; a directive of name
// is written without the name, and the CSDF-REPRESENTATIONS line and a
// directive of another representation are left blank; every other line is
// as written, so that a line keeps its number. An edge with clauses that
// writes none in name is refused.
func Switch(path, source, name string) (string, error) {
	tree, err := ParseRepresentations(path, source)
	if err != nil {
		return "", err
	}
	names := Representations(tree)
	if names == nil {
		return "", fmt.Errorf("the diagram declares no representations; it is in one already")
	}
	index := slices.Index(names, name)
	if index < 0 {
		return "", fmt.Errorf("the diagram declares no representation %s (%s)", name, strings.Join(names, ", "))
	}
	lines := strings.Split(source, "\n")
	err = Walk(tree.Body, func(e Element) error {
		at := e.Position().Line - 1
		switch e := e.(type) {
		case *RepresentationsSyntax:
			lines[at] = ""
		case directiveElement:
			lines[at] = switchDirective(lines[at], e, name)
		}
		if l, ok := labelOf(e); ok {
			var err error
			lines[at], err = switchLabel(lines[at], l.Edge, l.Line, l.Segments, index, name, l.HasEvent)
			return err
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return strings.Join(lines, "\n"), nil
}

// switchDirective is line, where the directive d is written, without the
// representation d names when that is name, and blank when it is another.
func switchDirective(line string, d directiveElement, name string) string {
	if d.directiveOf().Representation != name {
		return ""
	}
	return line[:byteAt(line, d.Position().Col)] + "' " + d.marker() + " " + line[byteAt(line, d.directiveOf().BodyCol):]
}

// switchLabel is line, the edge named edge written on the line numbered
// lineNo, its label holding segments, with the segment at index alone; an
// edge has an event, which the first segment's text holds and every
// segment shares. An edge with clauses missing the segment, of the
// representation name, is refused.
func switchLabel(line, edge string, lineNo int, segments []SegmentSyntax, index int, name string, hasEvent bool) (string, error) {
	if len(segments) == 0 {
		return line, nil
	}
	if index >= len(segments) {
		return "", &ParseError{Line: lineNo, err: fmt.Errorf("line %d: the edge %s writes no clause in the representation %s", lineNo, edge, name)}
	}
	line, cr := strings.CutSuffix(line, "\r")
	starts := make([]int, len(segments))
	for i, s := range segments {
		starts[i] = byteAt(line, s.Col)
	}
	end := len(line)
	if index+1 < len(segments) {
		end = starts[index+1]
	}
	head := strings.TrimRight(line[:starts[0]], " \t")
	var body string
	if index == 0 {
		body = strings.TrimSpace(line[starts[0]:end])
	} else {
		body = strings.TrimSpace(line[starts[index]+len(segmentSeparator) : end])
	}
	out := head
	switch {
	case body != "":
		out = head + " " + body
	case !hasEvent:
		out = strings.TrimRight(strings.TrimSuffix(head, ":"), " \t")
	}
	if cr {
		out += "\r"
	}
	return out, nil
}

// byteAt is the byte offset in line of the column col, counted in code
// points from 1.
func byteAt(line string, col int) int {
	offset := 0
	for i := 1; i < col && offset < len(line); i++ {
		_, size := utf8.DecodeRuneInString(line[offset:])
		offset += size
	}
	return offset
}
