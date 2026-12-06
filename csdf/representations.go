package csdf

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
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
	modeLines := map[string]int{}
	languages := map[string]int{}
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

// ConjunctCounter counts the conjuncts of the clauses of a diagram's
// representations as their glues read them (docs/REPRESENTATIONS.md,
// Conjuncts).
type ConjunctCounter interface {
	// Reads refuses the representation named, recording language, nil
	// for none, when the counter cannot count its clauses.
	Reads(representation string, language *LanguageSyntax) error
	// Count is how many conjuncts c, a clause of role written in the
	// representation named, which records language, has.
	Count(representation string, language *LanguageSyntax, c *ClauseSyntax, role core.Role) (int, error)
}

// CheckConjuncts refuses tree, of a diagram declaring representations,
// when counter cannot count the clauses of one of them, or when the guards
// of a label's segments have unlike numbers of conjuncts by counter, or
// its posts do among the representations whose post mode is predicate; a
// clause not written, or written empty, is not counted, and counter is
// asked only of a clause written in two segments at least.
func CheckConjuncts(tree *SyntaxTree, counter ConjunctCounter) error {
	names := Representations(tree)
	if names == nil {
		return nil
	}
	modes := map[string]string{}
	languages := map[string]*LanguageSyntax{}
	_ = Walk(tree.Body, func(e Element) error {
		switch e := e.(type) {
		case *PostModeSyntax:
			modes[e.Representation] = e.Mode
		case *LanguageSyntax:
			languages[e.Representation] = e
		}
		return nil
	})
	for _, name := range names {
		if err := counter.Reads(name, languages[name]); err != nil {
			return fmt.Errorf("csdf.CheckConjuncts: %w", err)
		}
	}
	return Walk(tree.Body, func(e Element) error {
		l, ok := labelOf(e)
		if !ok {
			return nil
		}
		guards := make([]*ClauseSyntax, len(l.Segments))
		posts := make([]*ClauseSyntax, len(l.Segments))
		for i, seg := range l.Segments {
			guards[i] = seg.Guard
			if modes[names[i]] != PostModeNextStateFunc {
				posts[i] = seg.Post
			}
		}
		at := func(i int) (string, *LanguageSyntax) { return names[i], languages[names[i]] }
		if err := likeConjuncts(l, core.RoleGuard, guards, at, counter); err != nil {
			return err
		}
		return likeConjuncts(l, core.RolePost, posts, at, counter)
	})
}

// likeConjuncts refuses the clauses of role written by the segments of l
// unless counter reads them as having as many conjuncts each.
func likeConjuncts(l label, role core.Role, clauses []*ClauseSyntax, at func(int) (string, *LanguageSyntax), counter ConjunctCounter) error {
	var written []int
	for i, c := range clauses {
		if c != nil && c.Text != "" {
			written = append(written, i)
		}
	}
	if len(written) < 2 {
		return nil
	}
	first, want := -1, 0
	for _, i := range written {
		name, language := at(i)
		n, err := counter.Count(name, language, clauses[i], role)
		if err != nil {
			return &ParseError{Line: l.Line, err: fmt.Errorf("csdf.CheckConjuncts: the %s at line %d: the %s in %s: %w", l.Name, l.Line, role, name, err)}
		}
		if first < 0 {
			first, want = i, n
		} else if n != want {
			a, _ := at(first)
			return unlikeConjuncts(l.Name, l.Line, string(role), a, want, name, n)
		}
	}
	return nil
}

func unlikeConjuncts(name string, line int, which, a string, n int, b string, m int) error {
	return &ParseError{Line: line, err: fmt.Errorf("csdf.CheckConjuncts: the %s at line %d: the %s has %d conjuncts in %s and %d in %s", name, line, which, n, a, m, b)}
}
