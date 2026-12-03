package csdf

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v12/csdf/ident"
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
	tree, err := parseSource(path, source, true)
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
	for _, e := range tree.Body {
		if r, ok := e.(*RepresentationsSyntax); ok {
			return r.Names
		}
	}
	return nil
}

// RepresentationsRefusal is the refusal of a diagram declaring
// representations, at line, by a reader of one representation.
func RepresentationsRefusal(line int) error {
	return &ParseError{Line: line, err: fmt.Errorf("the diagram declares representations at line %d (' %s); print one by csdfswitch -representation NAME", line, representationsMarker)}
}

// CheckOneRepresentation refuses tree when it declares representations or
// an edge of it holds more than one segment, as Parse refuses its source.
func CheckOneRepresentation(tree *SyntaxTree) error {
	var err error
	walkElements(tree.Body, func(e Element) {
		if err != nil {
			return
		}
		switch e := e.(type) {
		case *RepresentationsSyntax:
			err = RepresentationsRefusal(e.Line)
		case *StartEdgeSyntax:
			err = oneSegment(e.Line, e.Segments)
		case *EdgeSyntax:
			err = oneSegment(e.Line, e.Segments)
		case *EndEdgeSyntax:
			err = oneSegment(e.Line, e.Segments)
		}
	})
	return err
}

func oneSegment(line int, segments []SegmentSyntax) error {
	if len(segments) > 1 {
		return &ParseError{Line: line, err: fmt.Errorf("line %d: the label holds %d segments, and the diagram declares no representations (' %s)", line, len(segments), representationsMarker)}
	}
	return nil
}

// walkElements calls f on each element of body, those in state blocks too.
func walkElements(body []Element, f func(Element)) {
	for _, e := range body {
		f(e)
		if s, ok := e.(*StateSyntax); ok {
			walkElements(s.Body, f)
		}
	}
}

// declaredRepresentations reads the CSDF-REPRESENTATIONS line of source,
// outside CSDF-IGNORE regions: the names it declares and its line, nil and
// 0 when there is none.
func declaredRepresentations(source string) ([]string, int, error) {
	var names []string
	at := 0
	for i, l := range strings.Split(BlankIgnoreRegions(source), "\n") {
		body, ok := markerBodyOf(l, representationsMarker)
		if !ok {
			continue
		}
		line := i + 1
		if at != 0 {
			return nil, 0, &ParseError{Line: line, err: fmt.Errorf("the %s at line %d: the diagram declares its representations at line %d already", representationsMarker, line, at)}
		}
		fields := strings.Fields(body)
		if len(fields) < 2 {
			return nil, 0, &ParseError{Line: line, err: fmt.Errorf("the %s line at line %d: expected two names at least, not %q", representationsMarker, line, strings.TrimSpace(body))}
		}
		for j, n := range fields {
			if err := ident.CheckName(n); err != nil {
				return nil, 0, &ParseError{Line: line, err: fmt.Errorf("the %s line at line %d: %w", representationsMarker, line, err)}
			}
			if slices.Contains(fields[:j], n) {
				return nil, 0, &ParseError{Line: line, err: fmt.Errorf("the %s line at line %d declares %s twice", representationsMarker, line, n)}
			}
		}
		names, at = fields, line
	}
	return names, at, nil
}

// representationOf splits body, the rest of a directive of one
// representation at line, into the representation it names and the rest,
// when the diagram declares representations; when it declares none, the
// directive names none and is body as a whole.
func (p *sourceParser) representationOf(marker string, line int, body string) (string, string, error) {
	if p.representations == nil {
		return "", body, nil
	}
	rest := strings.TrimLeft(body, " \t")
	end := strings.IndexAny(rest, " \t\r")
	if end < 0 {
		end = len(rest)
	}
	name := rest[:end]
	if name == "" {
		return "", "", fmt.Errorf("the %s line at line %d names no representation; expected one of %s", marker, line, strings.Join(p.representations, ", "))
	}
	if !slices.Contains(p.representations, name) {
		return "", "", fmt.Errorf("the %s line at line %d names %s, which is no representation the diagram declares (%s)", marker, line, name, strings.Join(p.representations, ", "))
	}
	return name, rest[end:], nil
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
	var err error
	walkElements(tree.Body, func(e Element) {
		if err != nil {
			return
		}
		switch e := e.(type) {
		case *PostModeSyntax:
			if at, ok := modeLines[e.Representation]; ok {
				err = &ParseError{Line: e.Line, err: fmt.Errorf("the CSDF-POST-MODE at line %d: the representation %s records its post mode at line %d already", e.Line, e.Representation, at)}
			}
			modes[e.Representation], modeLines[e.Representation] = e.Mode, e.Line
		case *LanguageSyntax:
			if at, ok := languages[e.Representation]; ok {
				err = &ParseError{Line: e.Line, err: fmt.Errorf("the CSDF-LANGUAGE at line %d: the representation %s records its language at line %d already", e.Line, e.Representation, at)}
			}
			languages[e.Representation] = e.Line
		case *InputsSyntax:
			key := [2]string{e.Representation, e.Channel}
			if at, ok := inputs[key]; ok {
				err = &ParseError{Line: e.Line, err: fmt.Errorf("the CSDF-INPUTS of %s at line %d: the channel %s has one in the representation %s at line %d already", e.Channel, e.Line, e.Channel, e.Representation, at)}
			}
			inputs[key] = e.Line
		}
	})
	if err != nil {
		return err
	}
	walkElements(tree.Body, func(e Element) {
		if err != nil {
			return
		}
		switch e := e.(type) {
		case *StartEdgeSyntax:
			err = checkConjuncts("[*] --> "+e.Dst, e.Line, names, modes, e.Segments)
		case *EdgeSyntax:
			err = checkConjuncts(e.Src+" --> "+e.Dst, e.Line, names, modes, e.Segments)
		case *EndEdgeSyntax:
			err = checkConjuncts(e.Src+" --> [*]", e.Line, names, modes, e.Segments)
		}
	})
	return err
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
	return &ParseError{Line: line, err: fmt.Errorf("line %d: the edge %s: the %s has %d conjuncts in %s and %d in %s", line, edge, which, n, a, m, b)}
}

// conjunctCount is how many conjuncts c has; ok is false when c is not
// written or written empty.
func conjunctCount(c *ClauseSyntax) (n int, ok bool) {
	if c == nil || c.Text == "" {
		return 0, false
	}
	return len(c.Syntax.Conjuncts), true
}
