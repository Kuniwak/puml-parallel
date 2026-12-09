package csdf

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// Switch is source, a diagram declaring representations, in the
// representation name alone (docs/REPRESENTATIONS.md, csdfswitch): each label
// with clauses holds the event and the segment of name; a directive of name
// is written without the name, and the CSDF-REPRESENTATIONS line and a
// directive of another representation are left blank; every other line is
// as written, so that a line keeps its number. A label with clauses that
// writes none in name is refused.
func Switch(path string, r io.Reader, name string) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("csdf.Switch: %w", err)
	}
	source := string(raw)
	tree, err := ParseRepresentations(path, strings.NewReader(source))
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

// Switched is a diagram in one of its representations: Source as Switch
// prints it in Name, or Err, Switch's refusal of it.
type Switched struct {
	Name   string
	Source string
	Err    error
}

// SwitchEach is source in each representation it declares, in the order
// declared (Switch); nil for a diagram declaring none. A source that does
// not read is refused; a representation Switch refuses is a Switched with
// its Err, the others printed still.
func SwitchEach(path string, r io.Reader) ([]Switched, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("csdf.SwitchEach: %w", err)
	}
	source := string(raw)
	tree, err := ParseRepresentations(path, strings.NewReader(source))
	if err != nil {
		return nil, err
	}
	names := cst.Representations(tree)
	if names == nil {
		return nil, nil
	}
	lines := strings.Split(source, "\n")
	out := make([]Switched, 0, len(names))
	for _, name := range names {
		rewrites, err := project(tree, lines, name)
		if err != nil {
			out = append(out, Switched{Name: name, Err: err})
			continue
		}
		out = append(out, Switched{Name: name, Source: printRewrites(lines, rewrites)})
	}
	return out, nil
}

// rewrite is the text that takes the place of the lines from Line to
// EndLine, of which it may hold fewer.
type rewrite struct {
	Line, EndLine int
	Text          string
}

// project is how tree, read from lines, reads in the representation name
// alone: a rewrite of each line that differs.
func project(tree *cst.SyntaxTree, lines []string, name string) ([]rewrite, error) {
	names := cst.Representations(tree)
	if names == nil {
		return nil, fmt.Errorf("csdf.Switch: the diagram declares no representations; it is in one already")
	}
	index := slices.Index(names, name)
	if index < 0 {
		return nil, fmt.Errorf("csdf.Switch: the diagram declares no representation %s (%s)", name, strings.Join(names, ", "))
	}
	var out []rewrite
	err := cst.Walk(tree.Body, func(e cst.Element) error {
		at := e.Position().Line
		switch e := e.(type) {
		case *cst.RepresentationsSyntax:
			out = append(out, rewrite{Line: at, EndLine: at})
		case cst.DirectiveElement:
			text, err := switchDirective(lines[at-1], e, name)
			if err != nil {
				return fmt.Errorf("csdf.Switch: line %d: %w", at, err)
			}
			out = append(out, rewrite{Line: at, EndLine: at, Text: text})
		}
		if l, ok := cst.LabelOf(e); ok && len(l.Segments) > 0 {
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
// it takes the place of, so that every line keeps its number, and a line it
// leaves blank the CR of a CRLF.
func printRewrites(lines []string, rewrites []rewrite) string {
	out := slices.Clone(lines)
	for _, r := range rewrites {
		text := strings.Split(r.Text, "\n")
		for i := range r.EndLine - r.Line + 1 {
			at := r.Line - 1 + i
			out[at] = blanked(lines[at])
			if i < len(text) && text[i] != "" {
				out[at] = text[i]
			}
		}
	}
	return strings.Join(out, "\n")
}

// switchDirective is line, where the directive d is written, without the
// representation d names when that is name, and blank when it is another;
// its columns counted without the CR of a CRLF, which it keeps.
func switchDirective(line string, d cst.DirectiveElement, name string) (string, error) {
	if d.DirectiveOf().Representation != name {
		return "", nil
	}
	written, cr := strings.CutSuffix(line, "\r")
	at, err := ByteOffset(written, d.Position().Col)
	if err != nil {
		return "", err
	}
	body, err := ByteOffset(written, d.DirectiveOf().BodyCol)
	if err != nil {
		return "", err
	}
	return written[:at] + "' " + d.Marker() + " " + written[body:] + crIf(cr), nil
}

// switchLabel is the rewrite of the label l, written on written, with its
// segment at index alone. A label with clauses missing the segment, of the
// representation name, is refused.
func switchLabel(written []string, l cst.Label, index int, name string) (rewrite, error) {
	if index >= len(l.Segments) {
		return rewrite{}, &ParseError{Line: l.Line, err: fmt.Errorf("csdf.Switch: the %s at line %d writes no clause in the representation %s", l.Name, l.Line, name)}
	}
	last, cr := strings.CutSuffix(written[len(written)-1], "\r")
	text := strings.Join(append(slices.Clone(written[:len(written)-1]), last), "\n")
	offset := func(p cst.Pos) (int, error) {
		at, err := Offset(text, cst.Pos{Line: p.Line - l.Line + 1, Col: p.Col})
		if err != nil {
			return 0, fmt.Errorf("csdf.Switch: the label at line %d: %w", l.Line, err)
		}
		return at, nil
	}
	start, err := offset(l.Segments[index].Pos)
	if err != nil {
		return rewrite{}, err
	}
	if index > 0 {
		start += len(segmentSeparator)
	}
	end := len(text)
	if index+1 < len(l.Segments) {
		if end, err = offset(l.Segments[index+1].Pos); err != nil {
			return rewrite{}, err
		}
	}
	first, err := offset(l.Segments[0].Pos)
	if err != nil {
		return rewrite{}, err
	}
	head := strings.TrimRight(text[:first], " \t")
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
