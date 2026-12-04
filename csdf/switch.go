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
	lines := strings.Split(source, "\n")
	rewrites, err := project(tree, lines, name)
	if err != nil {
		return "", err
	}
	return printRewrites(lines, rewrites), nil
}

// rewrite is the text that takes the place of the lines from Line to
// EndLine, of which it may hold fewer.
type rewrite struct {
	Line, EndLine int
	Text          string
}

// project is how tree, read from lines, reads in the representation name
// alone: a rewrite of each line that differs.
func project(tree *SyntaxTree, lines []string, name string) ([]rewrite, error) {
	names := Representations(tree)
	if names == nil {
		return nil, fmt.Errorf("csdf.Switch: the diagram declares no representations; it is in one already")
	}
	index := slices.Index(names, name)
	if index < 0 {
		return nil, fmt.Errorf("csdf.Switch: the diagram declares no representation %s (%s)", name, strings.Join(names, ", "))
	}
	var out []rewrite
	err := Walk(tree.Body, func(e Element) error {
		at := e.Position().Line
		switch e := e.(type) {
		case *RepresentationsSyntax:
			out = append(out, rewrite{Line: at, EndLine: at})
		case directiveElement:
			out = append(out, rewrite{Line: at, EndLine: at, Text: switchDirective(lines[at-1], e, name)})
		}
		if r, ok, err := switchNoteLine(lines[at-1], e, index, name); ok || err != nil {
			if err != nil {
				return err
			}
			out = append(out, r)
		}
		if l, ok := labelOf(e); ok && len(l.Segments) > 0 {
			r, err := switchLabel(lines[l.Line-1:l.EndLine], l, index, name)
			if err != nil {
				return err
			}
			out = append(out, r)
		}
		return nil
	})
	return out, err
}

// printRewrites is lines with rewrites in place, each on as many lines as
// it takes the place of, so that every line keeps its number.
func printRewrites(lines []string, rewrites []rewrite) string {
	out := slices.Clone(lines)
	for _, r := range rewrites {
		text := strings.Split(r.Text, "\n")
		for i := range r.EndLine - r.Line + 1 {
			out[r.Line-1+i] = ""
			if i < len(text) {
				out[r.Line-1+i] = text[i]
			}
		}
	}
	return strings.Join(out, "\n")
}

// switchDirective is line, where the directive d is written, without the
// representation d names when that is name, and blank when it is another.
func switchDirective(line string, d directiveElement, name string) string {
	if d.directiveOf().Representation != name {
		return ""
	}
	return line[:byteAt(line, d.Position().Col)] + "' " + d.marker() + " " + line[byteAt(line, d.directiveOf().BodyCol):]
}

// switchLabel is the rewrite of the label l, written on written, with its
// segment at index alone. An edge with clauses missing the segment, of the
// representation name, is refused.
func switchLabel(written []string, l label, index int, name string) (rewrite, error) {
	if index >= len(l.Segments) {
		return rewrite{}, &ParseError{Line: l.Line, err: fmt.Errorf("csdf.Switch: the edge %s at line %d writes no clause in the representation %s", l.Edge, l.Line, name)}
	}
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
	return rewrite{Line: l.Line, EndLine: l.EndLine, Text: out}, nil
}

// switchNoteLine is the rewrite of line, where e, a sync, a constrain or an
// assume with segments, is written, with its segment at index alone; ok is
// false when e is none of them or holds no segment. One missing the segment,
// of the representation name, is refused.
func switchNoteLine(line string, e Element, index int, name string) (r rewrite, ok bool, err error) {
	var what string
	var n int
	switch e := e.(type) {
	case *AssumeSyntax:
		what, n = "assume", len(e.Segments)
	default:
		d, isDirective := noteDirectiveOf(e)
		if !isDirective || len(d.Segments) == 0 {
			return rewrite{}, false, nil
		}
		what, n = d.Name, len(d.Segments)
	}
	at := e.Position()
	if index >= n {
		return rewrite{}, false, &ParseError{Line: at.Line, err: fmt.Errorf("csdf.Switch: the %s at line %d writes no clause in the representation %s", what, at.Line, name)}
	}
	written, cr := strings.CutSuffix(line, "\r")
	indent := written[:byteAt(written, at.Col)]
	pieces := splitSegments(written[len(indent):])
	out := strings.TrimRight(pieces[0].Text, " \t")
	if index > 0 {
		head, _, _ := strings.Cut(out, ";")
		if _, isAssume := e.(*AssumeSyntax); isAssume {
			head = "assume"
		}
		out = strings.TrimRight(strings.TrimRight(head, " \t")+" "+strings.TrimSpace(pieces[index].Text), " ")
	}
	if cr {
		out += "\r"
	}
	return rewrite{Line: at.Line, EndLine: at.Line, Text: indent + out}, true, nil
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
