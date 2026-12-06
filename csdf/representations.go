package csdf

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
)

// representationsMarker opens the line declaring the representations of a
// diagram (docs/REPRESENTATIONS.md).
const representationsMarker = "CSDF-REPRESENTATIONS"

// RepresentationsSyntax is a CSDF-REPRESENTATIONS line: the representations
// the clauses of the diagram are written in, by Names, in order.
type RepresentationsSyntax struct {
	Pos
	Names []string
}

// ParseRepresentations reads the concrete syntax tree of the diagram in
// source as Parse does, but of a diagram declaring representations too
// (docs/REPRESENTATIONS.md): its labels hold a segment per representation,
// and its directives of one representation name it. A diagram declaring
// none is read as Parse reads it.
func ParseRepresentations(path, source string) (*SyntaxTree, error) {
	tree, err := parseSource(path, source, true, false)
	if err != nil {
		return nil, err
	}
	if err := checkRepresentations(tree); err != nil {
		return nil, err
	}
	return tree, nil
}

// Representations is the names tree declares by its CSDF-REPRESENTATIONS
// line, nil when it declares none.
func Representations(tree *SyntaxTree) []string {
	if r := declaration(tree); r != nil {
		return r.Names
	}
	return nil
}

// declaration is the CSDF-REPRESENTATIONS line of tree, nil when none.
func declaration(tree *SyntaxTree) *RepresentationsSyntax {
	var found *RepresentationsSyntax
	_ = Walk(tree.Body, func(e Element) error {
		if r, ok := e.(*RepresentationsSyntax); ok && found == nil {
			found = r
		}
		return nil
	})
	return found
}

// declarationLine is the line of the CSDF-REPRESENTATIONS line of tree, 0
// when none.
func declarationLine(tree *SyntaxTree) int {
	if r := declaration(tree); r != nil {
		return r.Line
	}
	return 0
}

// RepresentationsRefusal is the refusal of a diagram declaring
// representations, at line, by a reader of one representation.
func RepresentationsRefusal(line int) error {
	return &ParseError{Line: line, err: &representationsRefusal{line: line}}
}

type representationsRefusal struct{ line int }

func (e *representationsRefusal) Error() string {
	return fmt.Sprintf("csdf.Parse: the diagram declares representations at line %d (' %s); print one by csdfswitch -representation NAME", e.line, representationsMarker)
}

// DeclaresRepresentations says whether err is the refusal of a diagram
// declaring representations by a reader of one (RepresentationsRefusal).
func DeclaresRepresentations(err error) bool {
	var r *representationsRefusal
	return errors.As(err, &r)
}

// RecordedLanguages are the CSDF-LANGUAGE directives of tree, a diagram
// declaring representations, by the representation each names.
func RecordedLanguages(tree *SyntaxTree) map[string]*LanguageSyntax {
	languages := map[string]*LanguageSyntax{}
	_ = Walk(tree.Body, func(e Element) error {
		if l, ok := e.(*LanguageSyntax); ok {
			languages[l.Representation] = l
		}
		return nil
	})
	return languages
}

// CheckOneRepresentation refuses tree when it declares representations, a
// directive of it names a representation, or an edge of it holds more than
// one segment, as Parse refuses its source.
func CheckOneRepresentation(tree *SyntaxTree) error {
	return Walk(tree.Body, func(e Element) error {
		switch e := e.(type) {
		case *RepresentationsSyntax:
			return RepresentationsRefusal(e.Line)
		case directiveElement:
			if r := e.directiveOf().Representation; r != "" {
				return &ParseError{Line: e.Position().Line, err: fmt.Errorf("csdf.CheckOneRepresentation: the %s at line %d names the representation %s, and the diagram declares none (' %s)", e.marker(), e.Position().Line, r, representationsMarker)}
			}
		}
		if l, ok := labelOf(e); ok {
			return oneSegment(l.Name, l.Line, l.Segments)
		}
		return nil
	})
}

func oneSegment(name string, line int, segments []SegmentSyntax) error {
	if len(segments) > 1 {
		return &ParseError{Line: line, err: fmt.Errorf("csdf.CheckOneRepresentation: the %s at line %d holds %d segments, and the diagram declares no representations (' %s)", name, line, len(segments), representationsMarker)}
	}
	return nil
}

// Walk calls f on each element of body, those in state blocks and the
// lines of notes too, in the order written, and stops at the first error f
// returns.
func Walk(body []Element, f func(Element) error) error {
	for _, e := range body {
		if err := f(e); err != nil {
			return err
		}
		var inner []Element
		switch e := e.(type) {
		case *StateSyntax:
			inner = e.Body
		case *NoteSyntax:
			inner = e.Lines
		}
		if err := Walk(inner, f); err != nil {
			return err
		}
	}
	return nil
}

// readRepresentations reads body, the rest of a CSDF-REPRESENTATIONS line
// at the current position, and consumes the line.
func (p *sourceParser) readRepresentations(body string) error {
	at := p.here()
	if p.declaredAt != 0 {
		return &ParseError{Line: at.Line, err: fmt.Errorf("the %s at line %d: the diagram declares its representations at line %d already", representationsMarker, at.Line, p.declaredAt)}
	}
	names := strings.Fields(body)
	if len(names) < 2 {
		return &ParseError{Line: at.Line, err: fmt.Errorf("the %s line at line %d: expected two names at least, not %q", representationsMarker, at.Line, strings.TrimSpace(body))}
	}
	for i, n := range names {
		if err := ident.CheckName(n); err != nil {
			return &ParseError{Line: at.Line, err: fmt.Errorf("the %s line at line %d: %w", representationsMarker, at.Line, err)}
		}
		if slices.Contains(names[:i], n) {
			return &ParseError{Line: at.Line, err: fmt.Errorf("the %s line at line %d declares %s twice", representationsMarker, at.Line, n)}
		}
	}
	p.declaredAt = at.Line
	*p.sink = append(*p.sink, &RepresentationsSyntax{Pos: at, Names: names})
	p.skipLine()
	return nil
}

// directiveOf splits body, the rest of a line of a directive of one
// representation opened by marker at the current position, into its
// Directive and its body: the representation it names first, when the
// diagram declares representations; when it declares none, it names none
// and its body is the whole.
func (p *sourceParser) directiveOf(marker, body string) (Directive, string, error) {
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
			return Directive{}, "", fmt.Errorf("the %s line at line %d names no representation; expected one of %s", marker, line, strings.Join(p.representations, ", "))
		}
		if !slices.Contains(p.representations, name) {
			return Directive{}, "", fmt.Errorf("the %s line at line %d names %s, which is no representation the diagram declares (%s)", marker, line, name, strings.Join(p.representations, ", "))
		}
		rest = strings.TrimLeft(rest[end:], " \t")
		if strings.TrimSpace(rest) == "" {
			return Directive{}, "", fmt.Errorf("the %s line at line %d names %s and holds nothing after it", marker, line, name)
		}
	}
	return Directive{Representation: name, BodyCol: p.colOf(rest)}, rest, nil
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
func checkRepresentations(tree *SyntaxTree) error {
	if Representations(tree) == nil {
		return nil
	}
	languages := map[string]int{}
	modeLines := map[string]int{}
	inputs := map[[2]string]int{}
	return Walk(tree.Body, func(e Element) error {
		switch e := e.(type) {
		case *PostModeSyntax:
			if at, ok := modeLines[e.Representation]; ok {
				return &ParseError{Line: e.Line, err: fmt.Errorf("csdf.ParseRepresentations: the CSDF-POST-MODE at line %d: the representation %s records its post mode at line %d already", e.Line, e.Representation, at)}
			}
			modeLines[e.Representation] = e.Line
		case *LanguageSyntax:
			if at, ok := languages[e.Representation]; ok {
				return &ParseError{Line: e.Line, err: fmt.Errorf("csdf.ParseRepresentations: the CSDF-LANGUAGE at line %d: the representation %s records its language at line %d already", e.Line, e.Representation, at)}
			}
			languages[e.Representation] = e.Line
		case *InputsSyntax:
			key := [2]string{e.Representation, e.Channel}
			if at, ok := inputs[key]; ok {
				return &ParseError{Line: e.Line, err: fmt.Errorf("csdf.ParseRepresentations: the CSDF-INPUTS of %s at line %d: the channel %s has one in the representation %s at line %d already", e.Channel, e.Line, e.Channel, e.Representation, at)}
			}
			inputs[key] = e.Line
		}
		return nil
	})
}
