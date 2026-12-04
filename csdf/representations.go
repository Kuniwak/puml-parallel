package csdf

import (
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
	return &ParseError{Line: line, err: fmt.Errorf("csdf.Parse: the diagram declares representations at line %d (' %s); print one by csdfswitch -representation NAME", line, representationsMarker)}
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
			return oneSegment(l.Line, l.Segments)
		}
		return nil
	})
}

func oneSegment(line int, segments []SegmentSyntax) error {
	if len(segments) > 1 {
		return &ParseError{Line: line, err: fmt.Errorf("csdf.CheckOneRepresentation: the label at line %d holds %d segments, and the diagram declares no representations (' %s)", line, len(segments), representationsMarker)}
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
// representations, when a representation declares a directive twice or the
// conjuncts of an edge's segments do not correspond
// (docs/REPRESENTATIONS.md, Conjuncts).
func checkRepresentations(tree *SyntaxTree) error {
	names := Representations(tree)
	if names == nil {
		return nil
	}
	modes := map[string]string{}
	languages := map[string]int{}
	modeLines := map[string]int{}
	inputs := map[[2]string]int{}
	err := Walk(tree.Body, func(e Element) error {
		switch e := e.(type) {
		case *PostModeSyntax:
			if at, ok := modeLines[e.Representation]; ok {
				return &ParseError{Line: e.Line, err: fmt.Errorf("csdf.ParseRepresentations: the CSDF-POST-MODE at line %d: the representation %s records its post mode at line %d already", e.Line, e.Representation, at)}
			}
			modes[e.Representation], modeLines[e.Representation] = e.Mode, e.Line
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
	if err != nil {
		return err
	}
	return Walk(tree.Body, func(e Element) error {
		if l, ok := labelOf(e); ok {
			return checkConjuncts(l.Edge, l.Line, names, modes, l.Segments)
		}
		if d, ok := noteDirectiveOf(e); ok {
			return checkConjuncts(d.Name, d.Line, names, modes, d.Segments)
		}
		return nil
	})
}

// noteDirective is a sync or a constrain: its Name, as "sync put", the line
// it is written on, and its segments.
type noteDirective struct {
	Name     string
	Line     int
	Segments []SegmentSyntax
}

// noteDirectiveOf is the noteDirective e is, when it is a sync or a
// constrain.
func noteDirectiveOf(e Element) (noteDirective, bool) {
	switch e := e.(type) {
	case *SyncSyntax:
		return noteDirective{Name: "sync " + e.Event, Line: e.Line, Segments: e.Segments}, true
	case *ConstrainSyntax:
		return noteDirective{Name: "constrain " + e.Event.Text, Line: e.Line, Segments: e.Segments}, true
	}
	return noteDirective{}, false
}

// checkConjuncts refuses the segments of the edge named edge at line when
// their guards have unlike numbers of conjuncts, or their posts do among
// the representations whose post mode is predicate; a clause not written,
// or written empty, is not counted.
func checkConjuncts(edge string, line int, names []string, modes map[string]string, segments []SegmentSyntax) error {
	guards, posts := -1, -1
	for i, seg := range segments {
		if n, ok := conjunctCount(seg.Guard); ok {
			if guards < 0 {
				guards = i
			} else if want, _ := conjunctCount(segments[guards].Guard); n != want {
				return unlikeConjuncts(edge, line, "guard", names[guards], want, names[i], n)
			}
		}
		if modes[names[i]] == PostModeNextStateFunc {
			continue
		}
		if n, ok := conjunctCount(seg.Post); ok {
			if posts < 0 {
				posts = i
			} else if want, _ := conjunctCount(segments[posts].Post); n != want {
				return unlikeConjuncts(edge, line, "post", names[posts], want, names[i], n)
			}
		}
	}
	return nil
}

func unlikeConjuncts(edge string, line int, which, a string, n int, b string, m int) error {
	return &ParseError{Line: line, err: fmt.Errorf("csdf.ParseRepresentations: the edge %s at line %d: the %s has %d conjuncts in %s and %d in %s", edge, line, which, n, a, m, b)}
}

// conjunctCount is how many conjuncts c has; ok is false when c is not
// written or written empty.
func conjunctCount(c *ClauseSyntax) (n int, ok bool) {
	if c == nil || c.Text == "" {
		return 0, false
	}
	return len(c.Syntax.Conjuncts), true
}
