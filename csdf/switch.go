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
			return switchLabel(lines, l, index, name)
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

// switchLabel writes into lines, those of the source, the label l with its
// segment at index alone, on as many lines as l is written on, blanking
// those it no longer needs. An edge with clauses missing the segment, of
// the representation name, is refused.
func switchLabel(lines []string, l label, index int, name string) error {
	if len(l.Segments) == 0 {
		return nil
	}
	if index >= len(l.Segments) {
		return &ParseError{Line: l.Line, err: fmt.Errorf("csdf.Switch: the edge %s at line %d writes no clause in the representation %s", l.Edge, l.Line, name)}
	}
	written := lines[l.Line-1 : l.EndLine]
	last, cr := strings.CutSuffix(written[len(written)-1], "\r")
	text := strings.Join(append(slices.Clone(written[:len(written)-1]), last), "\n")
	offset := func(p Pos) int {
		o := 0
		for _, w := range written[:p.Line-l.Line] {
			o += len(w) + 1
		}
		return o + byteAt(written[p.Line-l.Line], p.Col)
	}
	start := offset(l.Segments[index].Pos)
	if index > 0 {
		start += len(segmentSeparator)
	}
	end := len(text)
	if index+1 < len(l.Segments) {
		end = offset(l.Segments[index+1].Pos)
	}
	head := strings.TrimRight(text[:offset(l.Segments[0].Pos)], " \t")
	body := strings.TrimSpace(text[start:end])
	out := head
	switch {
	case body != "":
		out = head + " " + body
	case !l.HasEvent:
		out = strings.TrimRight(strings.TrimSuffix(head, ":"), " \t")
	}
	if cr {
		out += "\r"
	}
	outLines := strings.Split(out, "\n")
	for i := range written {
		written[i] = ""
		if i < len(outLines) {
			written[i] = outLines[i]
		}
	}
	return nil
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
