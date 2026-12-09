package csdf

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
)

// ParseRepresentations reads the concrete syntax tree of the diagram in
// source as Parse does, but of a diagram declaring representations too
// (docs/REPRESENTATIONS.md): its labels hold a segment per representation,
// and its directives of one representation name it. A diagram declaring
// none is read as Parse reads it.
func ParseRepresentations(path string, source io.Reader) (*cst.SyntaxTree, error) {
	tree, err := readSource(path, source, true, false)
	if err != nil {
		return nil, err
	}
	if err := checkRepresentations(tree); err != nil {
		return nil, err
	}
	return tree, nil
}

// declarationLine is the line of the CSDF-REPRESENTATIONS line of tree, 0
// when none.
func declarationLine(tree *cst.SyntaxTree) int {
	if rs := cst.ElementsOf[*cst.RepresentationsSyntax](tree.Body); len(rs) > 0 {
		return rs[0].Line
	}
	return 0
}

// RepresentationsRefusal is the refusal of a diagram declaring
// representations, at line, by a reader of one representation.
func RepresentationsRefusal(line int) error {
	return &ParseError{Line: line, err: fmt.Errorf("csdf.Parse: the diagram declares representations at line %d (' %s); print one by csdfswitch -representation NAME", line, cst.RepresentationsMarker)}
}

// RefuseRepresentations is the refusal of source when a line of it is a
// CSDF-REPRESENTATIONS line, found line by line without reading the rest
// of source, for a reader of PlantUML csdf may not read (pumllayout);
// nil when none is.
func RefuseRepresentations(r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("csdf.RefuseRepresentations: %w", err)
	}
	source := string(raw)
	for i, line := range strings.Split(source, "\n") {
		if _, ok := markerBodyOf(line, cst.RepresentationsMarker); ok {
			return RepresentationsRefusal(i + 1)
		}
	}
	return nil
}

// CheckOneRepresentation refuses tree when it declares representations, a
// directive of it names a representation, or an edge of it holds more than
// one segment, as Parse refuses its source.
func CheckOneRepresentation(tree *cst.SyntaxTree) error {
	return cst.Walk(tree.Body, func(e cst.Element) error {
		switch e := e.(type) {
		case *cst.RepresentationsSyntax:
			return RepresentationsRefusal(e.Line)
		case cst.DirectiveElement:
			if r := e.DirectiveOf().Representation; r != "" {
				return &ParseError{Line: e.Position().Line, err: fmt.Errorf("csdf.CheckOneRepresentation: the %s at line %d names the representation %s, and the diagram declares none (' %s)", e.Marker(), e.Position().Line, r, cst.RepresentationsMarker)}
			}
		}
		if l, ok := cst.LabelOf(e); ok {
			return oneSegment(l.Name, l.Line, l.Segments)
		}
		return nil
	})
}

func oneSegment(name string, line int, segments []cst.SegmentSyntax) error {
	if len(segments) > 1 {
		return &ParseError{Line: line, err: fmt.Errorf("csdf.CheckOneRepresentation: the %s at line %d holds %d segments, and the diagram declares no representations (' %s)", name, line, len(segments), cst.RepresentationsMarker)}
	}
	return nil
}

// readRepresentations reads body, the rest of a CSDF-REPRESENTATIONS line
// at the current position, and consumes the line.
func (p *sourceParser) readRepresentations(body string) error {
	at := p.here()
	if p.declaredAt != 0 {
		return &ParseError{Line: at.Line, err: fmt.Errorf("the %s at line %d: the diagram declares its representations at line %d already", cst.RepresentationsMarker, at.Line, p.declaredAt)}
	}
	names := strings.Fields(body)
	if len(names) < 2 {
		return &ParseError{Line: at.Line, err: fmt.Errorf("the %s line at line %d: expected two names at least, not %q", cst.RepresentationsMarker, at.Line, strings.TrimSpace(body))}
	}
	for i, n := range names {
		if err := ident.CheckName(n); err != nil {
			return &ParseError{Line: at.Line, err: fmt.Errorf("the %s line at line %d: %w", cst.RepresentationsMarker, at.Line, err)}
		}
		if slices.Contains(names[:i], n) {
			return &ParseError{Line: at.Line, err: fmt.Errorf("the %s line at line %d declares %s twice", cst.RepresentationsMarker, at.Line, n)}
		}
	}
	p.declaredAt = at.Line
	*p.sink = append(*p.sink, &cst.RepresentationsSyntax{Pos: at, Names: names})
	p.skipLine()
	return nil
}

// directiveOf splits body, the rest of a line of a directive of one
// representation opened by marker at the current position, into its
// Directive and its body: the representation it names first, when the
// diagram declares representations; when it declares none, it names none
// and its body is the whole.
func (p *sourceParser) directiveOf(marker, body string) (cst.Directive, string, error) {
	line := p.line
	rest := strings.TrimLeft(body, " \t")
	var name string
	if p.representations != nil {
		end := strings.IndexAny(rest, " \t\r")
		if end < 0 {
			end = len(rest)
		}
		name = rest[:end]
		if name == "" {
			return cst.Directive{}, "", fmt.Errorf("the %s line at line %d names no representation; expected one of %s", marker, line, strings.Join(p.representations, ", "))
		}
		if !slices.Contains(p.representations, name) {
			return cst.Directive{}, "", fmt.Errorf("the %s line at line %d names %s, which is no representation the diagram declares (%s)", marker, line, name, strings.Join(p.representations, ", "))
		}
		rest = strings.TrimLeft(rest[end:], " \t")
		if strings.TrimSpace(rest) == "" {
			return cst.Directive{}, "", fmt.Errorf("the %s line at line %d names %s and holds nothing after it", marker, line, name)
		}
	}
	return cst.Directive{Representation: name, BodyCol: p.colOf(rest)}, rest, nil
}

// colOf is the column at which rest, the end of the current line, starts.
func (p *sourceParser) colOf(rest string) int {
	end := p.pos
	for end < len(p.input) && p.input[end] != '\n' {
		end++
	}
	return p.col + utf8.RuneCountInString(p.input[p.pos:end-len(rest)])
}

// checkRepresentations refuses tree, of a diagram declaring
// representations, when a representation declares a directive twice.
func checkRepresentations(tree *cst.SyntaxTree) error {
	if cst.Representations(tree) == nil {
		return nil
	}
	languages := map[string]int{}
	modeLines := map[string]int{}
	inputs := map[[2]string]int{}
	return cst.Walk(tree.Body, func(e cst.Element) error {
		switch e := e.(type) {
		case *cst.PostModeSyntax:
			if at, ok := modeLines[e.Representation]; ok {
				return &ParseError{Line: e.Line, err: fmt.Errorf("csdf.ParseRepresentations: the CSDF-POST-MODE at line %d: the representation %s records its post mode at line %d already", e.Line, e.Representation, at)}
			}
			modeLines[e.Representation] = e.Line
		case *cst.LanguageSyntax:
			if at, ok := languages[e.Representation]; ok {
				return &ParseError{Line: e.Line, err: fmt.Errorf("csdf.ParseRepresentations: the CSDF-LANGUAGE at line %d: the representation %s records its language at line %d already", e.Line, e.Representation, at)}
			}
			languages[e.Representation] = e.Line
		case *cst.InputsSyntax:
			key := [2]string{e.Representation, e.Channel}
			if at, ok := inputs[key]; ok {
				return &ParseError{Line: e.Line, err: fmt.Errorf("csdf.ParseRepresentations: the CSDF-INPUTS of %s at line %d: the channel %s has one in the representation %s at line %d already", e.Channel, e.Line, e.Channel, e.Representation, at)}
			}
			inputs[key] = e.Line
		}
		return nil
	})
}
