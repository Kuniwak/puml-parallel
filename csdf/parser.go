package csdf

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
)

const (
	// segmentSeparator separates the segments of a label
	// (docs/REPRESENTATIONS.md, Segments).
	segmentSeparator = `\n`
)

// sourceParser reads the concrete syntax tree of a diagram.
type sourceParser struct {
	input string
	pos   int
	line  int
	col   int
	// sink is the body the comments, CSDF-IGNORE regions and CSDF-OBSERVE
	// lines read go to: the body being read.
	sink *[]cst.Element
	// representations are the names the diagram declares by its
	// CSDF-REPRESENTATIONS line, nil when it declares none.
	representations []string
	// probing is whether the parser reads the declaration of
	// representations alone: the directives of one representation are read
	// as comments and the segments of a label are not counted.
	probing bool
	// declaredAt is the line of the CSDF-REPRESENTATIONS line read, 0 for
	// none.
	declaredAt int
	// step2 is whether the clauses are read in the grammar of step 2
	// (clause.ParseStep2).
	step2 bool
}

// newSourceParser reads the concrete syntax tree of a diagram; its clauses are
// read as written, for the reader of their meaning (coreio's,
// csdf/clause).
func newSourceParser(input string) *sourceParser {
	return &sourceParser{
		input: input,
		pos:   0,
		line:  1,
		col:   1,
		sink:  &[]cst.Element{},
	}
}

func (p *sourceParser) here() cst.Pos { return cst.Pos{Line: p.line, Col: p.col} }

// comparePos orders positions as the source does.
func comparePos(a, b cst.Pos) int {
	if a.Line != b.Line {
		return a.Line - b.Line
	}
	return a.Col - b.Col
}

func (p *sourceParser) parse() (*cst.SyntaxTree, error) {
	tree := &cst.SyntaxTree{Pos: p.here()}
	p.sink = &tree.Body
	if err := refuseContinuedLines(p.input); err != nil {
		return nil, fmt.Errorf("csdf.Parser.Parse: %w", err)
	}

	if !p.expectString("@startuml") {
		return nil, fmt.Errorf("csdf.Parser.Parse: expected @startuml at line %d, col %d", p.line, p.col)
	}

	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.Parse: %w", err)
	}
	// The diagram name carries no meaning, but the rest of the line is kept
	// verbatim so that printing the diagram round-trips it.
	nameStart := p.pos
	for !p.isAtEnd() && p.peek() != '\n' {
		p.advance()
	}
	tree.Name = strings.TrimSpace(p.input[nameStart:p.pos])
	if !p.expectNewlines() {
		return nil, fmt.Errorf("csdf.Parser.Parse: expected newline after @startuml at line %d, col %d", p.line, p.col)
	}

	if err := p.parseBody(&tree.Body, nil); err != nil {
		return nil, fmt.Errorf("csdf.Parser.Parse: %w", err)
	}

	if !p.expectString("@enduml") {
		return nil, fmt.Errorf("csdf.Parser.Parse: expected @enduml at line %d, col %d", p.line, p.col)
	}
	return tree, nil
}

// parseBody reads elements into body up to @enduml, or, for the block of
// the state opened (nil at the top), up to the "}" that closes it, which it
// consumes.
func (p *sourceParser) parseBody(body *[]cst.Element, opened *cst.StateSyntax) error {
	outer := p.sink
	p.sink = body
	defer func() {
		p.sink = outer
		// A comment inside a line is read before the element of the line.
		slices.SortStableFunc(*body, func(a, b cst.Element) int { return comparePos(a.Position(), b.Position()) })
	}()
	for {
		if err := p.skipTrivia(); err != nil {
			return err
		}
		if p.isAtEnd() {
			if opened != nil {
				return fmt.Errorf("the block of the state %s at line %d, col %d is not closed", opened.ID, opened.Line, opened.Col)
			}
			return nil
		}
		if opened == nil && p.peekString("@enduml") {
			return nil
		}
		if opened != nil && p.peek() == '}' {
			p.advance()
			if err := p.skipInlineTrivia(); err != nil {
				return err
			}
			if !p.isAtEnd() && !p.expectNewlines() {
				return fmt.Errorf("expected newline after '}' at line %d, col %d", p.line, p.col)
			}
			return nil
		}
		e, err := p.parseElement()
		if err != nil {
			return err
		}
		*body = append(*body, e)
	}
}

func (p *sourceParser) parseElement() (cst.Element, error) {
	switch {
	case p.peek() == '!':
		return p.parsePragma()
	case p.peekString("state"):
		return p.parseState()
	case p.peekString("note"):
		return p.parseNote()
	case p.peekString(core.Pseudo):
		return p.parseStartEdge()
	}
	isEdge, err := p.isEdge()
	if err != nil {
		return nil, err
	}
	if isEdge {
		isEndEdge, err := p.isEndEdge()
		if err != nil {
			return nil, err
		}
		if isEndEdge {
			return p.parseEndEdge()
		}
		return p.parseEdge()
	}
	isStateVar, err := p.isStateVar()
	if err != nil {
		return nil, err
	}
	if isStateVar {
		return p.parseStateVar()
	}
	return nil, fmt.Errorf("unexpected syntax at line %d, col %d", p.line, p.col)
}

// parsePragma reads a line of PlantUML's preprocessor, "!name arg".
func (p *sourceParser) parsePragma() (*cst.PragmaSyntax, error) {
	at := p.here()
	p.advance() // !
	start := p.pos
	for !p.isAtEnd() && p.peek() != ' ' && p.peek() != '\t' && p.peek() != '\n' && p.peek() != '\r' {
		p.advance()
	}
	name := p.input[start:p.pos]
	if name == "" {
		return nil, fmt.Errorf("expected a preprocessor directive after '!' at line %d, col %d", at.Line, at.Col)
	}
	start = p.pos
	for !p.isAtEnd() && p.peek() != '\n' {
		p.advance()
	}
	arg := strings.TrimSpace(p.input[start:p.pos])
	p.expectNewlines()
	return &cst.PragmaSyntax{Pos: at, Name: name, Arg: arg}, nil
}

func (p *sourceParser) parseState() (*cst.StateSyntax, error) {
	at := p.here()
	if !p.expectString("state") {
		return nil, fmt.Errorf("csdf.Parser.parseState: expected 'state' at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
	}

	label, err := p.parseStateName()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
	}

	if !p.expectString("as") {
		return nil, fmt.Errorf("csdf.Parser.parseState: expected 'as' at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
	}

	id, err := p.parseName()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
	}
	state := &cst.StateSyntax{Pos: at, ID: id, Label: label}

	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
	}
	if p.expectString("<<") {
		start := p.pos
		for !p.isAtEnd() && p.peek() != '\n' && !p.peekString(">>") {
			p.advance()
		}
		state.Stereotype = strings.TrimSpace(p.input[start:p.pos])
		if !p.expectString(">>") || state.Stereotype == "" {
			return nil, fmt.Errorf("csdf.Parser.parseState: expected '<<stereotype>>' at line %d, col %d", p.line, p.col)
		}
		if err := p.skipInlineTrivia(); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
		}
	}
	if p.expectChar('{') {
		state.Composite = true
		if err := p.skipInlineTrivia(); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
		}
		if !p.expectNewlines() {
			return nil, fmt.Errorf("csdf.Parser.parseState: expected newline after '{' at line %d, col %d", p.line, p.col)
		}
		if err := p.parseBody(&state.Body, state); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseState: %w", err)
		}
		return state, nil
	}
	if !p.expectNewlines() {
		return nil, fmt.Errorf("csdf.Parser.parseState: expected newline after state declaration at line %d, col %d", p.line, p.col)
	}
	return state, nil
}

// parseStateVar reads "<state> : <name>" or "<state> : <name> ; <type>".
func (p *sourceParser) parseStateVar() (*cst.StateVarSyntax, error) {
	at := p.here()
	state, err := p.parseID()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStateVar: %w", err)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStateVar: %w", err)
	}
	if !p.expectChar(':') {
		return nil, fmt.Errorf("csdf.Parser.parseStateVar: expected ':' after state ID in variable declaration at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStateVar: %w", err)
	}
	lineAt, namePos := p.pos, p.here()
	name, err := p.parseDrawnName()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStateVar: %w", err)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStateVar: %w", err)
	}

	var typ string
	if p.expectChar(';') {
		if err := p.skipInlineTrivia(); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseStateVar: %w", err)
		}
		typ, err = p.parseUntil(';', '\n')
		if err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseStateVar: %w", err)
		}
		if p.peek() == ';' {
			return nil, fmt.Errorf("csdf.Parser.parseStateVar: unexpected ';' in variable type at line %d, col %d", p.line, p.col)
		}
		if typ, err = creole.Plain(typ, creole.InStateLine); err != nil {
			return nil, &ParseError{Line: at.Line, err: fmt.Errorf("csdf.Parser.parseStateVar: line %d, the type: %w", at.Line, err)}
		}
	}
	// PlantUML draws the line whole, so a marker may close in another part
	// of it than its own (docs/SYNTAX.md, Text as PlantUML draws it).
	if _, err := creole.Plain(strings.TrimSpace(stripBlockComments(p.input[lineAt:p.pos])), creole.StateLine); err != nil {
		return nil, &ParseError{Line: at.Line, err: fmt.Errorf("csdf.Parser.parseStateVar: line %d: %w", at.Line, err)}
	}
	endLine := p.line
	if !p.expectNewlines() {
		return nil, fmt.Errorf("csdf.Parser.parseStateVar: expected newline after variable declaration at line %d, col %d", p.line, p.col)
	}
	return &cst.StateVarSyntax{Pos: at, State: state, Name: name, NamePos: namePos, Type: typ, EndLine: endLine}, nil
}

func (p *sourceParser) parseStateName() (string, error) {
	at := p.here()
	if !p.expectChar('"') {
		return "", fmt.Errorf("csdf.Parser.parseStateName: expected '\"' at line %d, col %d", p.line, p.col)
	}

	start := p.pos
	for !p.isAtEnd() && p.peek() != '"' {
		if p.peek() == '\\' {
			line, col := p.line, p.col
			p.advance()
			if p.isAtEnd() {
				return "", fmt.Errorf("csdf.Parser.parseStateName: unexpected end of input in string at line %d, col %d", p.line, p.col)
			}
			if p.peek() == '"' {
				return "", fmt.Errorf("csdf.Parser.parseStateName: a state name holds no \\\", which PlantUML refuses, at line %d, col %d", line, col)
			}
		}
		p.advance()
	}
	written := p.input[start:p.pos]

	if !p.expectChar('"') {
		return "", fmt.Errorf("csdf.Parser.parseStateName: expected closing '\"' at line %d, col %d", p.line, p.col)
	}
	// The name is what PlantUML draws of it (docs/SYNTAX.md).
	name, err := creole.Plain(written, creole.StateName)
	if err != nil {
		return "", fmt.Errorf("csdf.Parser.parseStateName: the state name at line %d, col %d: %w", at.Line, at.Col, err)
	}
	return name, nil
}

func (p *sourceParser) parseStartEdge() (*cst.StartEdgeSyntax, error) {
	at := p.here()
	if !p.expectString(core.Pseudo) {
		return nil, fmt.Errorf("csdf.Parser.parseStartEdge: expected '%s' at line %d, col %d", core.Pseudo, p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStartEdge: %w", err)
	}

	if !p.expectString("-->") {
		return nil, fmt.Errorf("csdf.Parser.parseStartEdge: expected '-->' at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStartEdge: %w", err)
	}

	dst, err := p.parseName()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStartEdge: expected destination state ID after '-->' in start edge at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseStartEdge: %w", err)
	}

	edge := &cst.StartEdgeSyntax{Pos: at, Dst: dst}
	if p.peek() == ':' {
		p.advance() // consume ':'
		if err := p.skipInlineTrivia(); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseStartEdge: %w", err)
		}

		for {
			segAt := p.here()
			if len(edge.Segments) > 0 {
				p.expectString(segmentSeparator)
				if err := p.skipInlineTrivia(); err != nil {
					return nil, fmt.Errorf("csdf.Parser.parseStartEdge: %w", err)
				}
			}
			post, err := p.parseClause(at.Line, "post", p.parseUntilSemicolon, labelStart(len(edge.Segments)))
			if err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseStartEdge: %w", err)
			}
			edge.Segments = append(edge.Segments, cst.SegmentSyntax{Pos: segAt, Post: post})
			if p.peek() == ';' {
				return nil, fmt.Errorf("csdf.Parser.parseStartEdge: unexpected ';' in start edge post at line %d, col %d", p.line, p.col)
			}
			if !p.peekString(segmentSeparator) {
				break
			}
		}
		if err := p.checkSegments("label", at.Line, len(edge.Segments)); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseStartEdge: %w", err)
		}
	}

	edge.EndLine = p.line
	if !p.expectNewlines() {
		return nil, fmt.Errorf("csdf.Parser.parseStartEdge: expected newline after start edge declaration at line %d, col %d", p.line, p.col)
	}
	return edge, nil
}

func (p *sourceParser) parseEdge() (*cst.EdgeSyntax, error) {
	at := p.here()
	src, err := p.parseName()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}

	if !p.expectString("-->") {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: expected '-->' at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}

	dst, err := p.parseName()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}

	if !p.expectChar(':') {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: expected ':' at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}

	labelAt := p.pos
	event, err := p.parseEvent()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}

	edge := &cst.EdgeSyntax{Pos: at, Src: src, Dst: dst, Event: event}
	if p.peek() == ';' || p.peekString(segmentSeparator) {
		first := cst.SegmentSyntax{Pos: p.here()}
		if p.peek() == ';' {
			if err := p.parseEdgeClauses(at.Line, &first); err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
			}
		}
		edge.Segments = []cst.SegmentSyntax{first}
		for p.peekString(segmentSeparator) {
			seg := cst.SegmentSyntax{Pos: p.here()}
			p.expectString(segmentSeparator)
			if err := p.skipInlineTrivia(); err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
			}
			if p.peek() != ';' {
				return nil, fmt.Errorf("csdf.Parser.parseEdge: expected ';' after the separator %s at line %d, col %d", segmentSeparator, p.line, p.col)
			}
			if err := p.parseEdgeClauses(at.Line, &seg); err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
			}
			edge.Segments = append(edge.Segments, seg)
		}
		if err := p.checkSegments("label", at.Line, len(edge.Segments)); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
		}
	}
	if err := refuseMarkupAcross(at.Line, p.input[labelAt:p.pos], creole.InLabel); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: %w", err)
	}

	edge.EndLine = p.line
	if !p.expectNewlines() {
		return nil, fmt.Errorf("csdf.Parser.parseEdge: expected newline after edge declaration at line %d, col %d", p.line, p.col)
	}
	return edge, nil
}

// parseEdgeClauses reads "; guard" and "; post" if written, at the ";"
// opening them, into seg, of an edge written on line.
func (p *sourceParser) parseEdgeClauses(line int, seg *cst.SegmentSyntax) error {
	p.advance() // consume first ';'
	if err := p.skipInlineTrivia(); err != nil {
		return err
	}
	var err error
	seg.Guard, err = p.parseClause(line, "guard", p.parseUntilSemicolon, &creole.InLabel)
	if err != nil {
		return err
	}
	if err := p.skipInlineTrivia(); err != nil {
		return err
	}
	if p.peek() != ';' {
		return nil
	}
	p.advance() // consume second ';'
	if err := p.skipInlineTrivia(); err != nil {
		return err
	}
	seg.Post, err = p.parseClause(line, "post", p.parseUntilSemicolon, &creole.InLabel)
	if err != nil {
		return err
	}
	if p.peek() == ';' {
		return fmt.Errorf("unexpected ';' in edge post at line %d, col %d", p.line, p.col)
	}
	return nil
}

// checkSegments refuses what name names, written on line, with more
// segments, n, than the diagram declares representations, one when it
// declares none.
func (p *sourceParser) checkSegments(name string, line, n int) error {
	if n <= 1 || p.probing {
		return nil
	}
	if p.representations == nil {
		return &ParseError{Line: line, err: fmt.Errorf("the %s at line %d holds %d segments, separated by %s, and the diagram declares no representations (' %s)", name, line, n, segmentSeparator, cst.RepresentationsMarker)}
	}
	if n > len(p.representations) {
		return &ParseError{Line: line, err: fmt.Errorf("the %s at line %d holds %d segments, and the diagram declares %d representations (%s)", name, line, n, len(p.representations), strings.Join(p.representations, ", "))}
	}
	return nil
}

// parseClause reads a clause by read, written on line as the which of that
// line at where in it, into its syntax tree.
func (p *sourceParser) parseClause(line int, which string, read func() (string, error), where *creole.Where) (*cst.ClauseSyntax, error) {
	at := p.here()
	text, err := read()
	if err != nil {
		return nil, err
	}
	return clauseAt(at, line, which, text, p.step2, where)
}

// refuseMarkupAcross refuses markup in the label of an edge written on
// line as raw, which PlantUML draws a line between separators each, whole:
// a marker may close in another part of the line than its own, as the
// parts are read alone. Each line is read past its start, which the
// first part reads alone.
func refuseMarkupAcross(line int, raw string, where creole.Where) error {
	for _, piece := range splitSegments(cst.Pos{}, raw) {
		if _, err := creole.Plain(strings.TrimSpace(piece.Text()), where); err != nil {
			return &ParseError{Line: line, err: fmt.Errorf("line %d: %w", line, err)}
		}
	}
	return nil
}

// refuseContinuedLines refuses a line of input ending in a backslash that
// no backslash is before, which PlantUML continues on the next line.
func refuseContinuedLines(input string) error {
	for i, line := range strings.Split(input, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasSuffix(line, `\`) && !strings.HasSuffix(line, `\\`) {
			return &ParseError{Line: i + 1, err: fmt.Errorf("line %d: a line ending in a backslash, which PlantUML continues on the next: write &#92; for a backslash", i+1)}
		}
	}
	return nil
}

// labelStart is where in its label the segment numbered n of the label of
// a start edge or an end edge starts: the label's start, or a line after a
// separator, which is a break.
func labelStart(n int) *creole.Where {
	if n == 0 {
		return &creole.EdgeLabel
	}
	return &creole.LabelLine
}

// clauseAt reads text, a clause written at pos on line as the which of that
// line, into its syntax tree. A clause the clause grammar refuses is tagged
// with that line, not with where the parser stopped, which is past it; the
// column is 0, since the clause's own position is not the line's. The
// clause is read in the grammar of step 2 when step2, and as PlantUML draws
// it written at where, unless where is nil (docs/SYNTAX.md, Text as
// PlantUML draws it).
func clauseAt(pos cst.Pos, line int, which, text string, step2 bool, where *creole.Where) (*cst.ClauseSyntax, error) {
	if where != nil {
		plain, err := creole.Plain(text, *where)
		if err != nil {
			return nil, &ParseError{Line: line, err: fmt.Errorf("line %d, the %s: %w", line, which, err)}
		}
		text = plain
	}
	read := clause.ParseSyntax
	if step2 {
		read = clause.ParseSyntaxStep2
	}
	s, err := read(text)
	if err != nil {
		return nil, &ParseError{Line: line, err: fmt.Errorf("line %d, the %s: %w", line, which, err)}
	}
	return &cst.ClauseSyntax{Pos: pos, Text: text, Syntax: s}, nil
}

func (p *sourceParser) parseEvent() (cst.EventSyntax, error) {
	at := p.here()
	text, err := p.parseUntilSemicolon()
	if err != nil {
		return cst.EventSyntax{}, fmt.Errorf("csdf.Parser.parseEvent: %w", err)
	}
	if text == "" {
		return cst.EventSyntax{}, fmt.Errorf("csdf.Parser.parseEvent: expected event after ':' in edge at line %d, col %d", p.line, p.col)
	}
	text, err = creole.Plain(text, creole.EdgeLabel)
	if err != nil {
		return cst.EventSyntax{}, fmt.Errorf("csdf.Parser.parseEvent: line %d: %w", p.line, err)
	}
	e, err := eventSyntax(at, text)
	if err != nil {
		return cst.EventSyntax{}, fmt.Errorf("csdf.Parser.parseEvent: line %d: %w", p.line, err)
	}
	return e, nil
}

// eventSyntax reads text, an event written at pos.
func eventSyntax(pos cst.Pos, text string) (cst.EventSyntax, error) {
	e, err := ParseEvent(text)
	if err != nil {
		return cst.EventSyntax{}, err
	}
	out := cst.EventSyntax{Pos: pos, Text: text, Channel: e.Channel()}
	for _, f := range e.Fields() {
		out.Fields = append(out.Fields, cst.FieldSyntax{Dir: string(f.Dir), Name: f.Name})
	}
	return out, nil
}

func (p *sourceParser) parseID() (string, error) {
	var result strings.Builder

	if p.isAtEnd() || !ident.IsRune(p.peekRune()) {
		return "", fmt.Errorf("csdf.Parser.parseID: expected identifier at line %d, col %d", p.line, p.col)
	}

	for !p.isAtEnd() {
		r, size := p.peekRuneSize()
		if !ident.IsRune(r) {
			break
		}
		result.WriteRune(r)
		for i := 0; i < size; i++ {
			p.advance()
		}
	}

	return result.String(), nil
}

// parseName reads an identifier that names something, refusing one that
// ident.CheckName refuses. The probes read with parseID, which only reads.
func (p *sourceParser) parseName() (string, error) {
	line, col := p.line, p.col
	name, err := p.parseID()
	if err != nil {
		return "", err
	}
	if err := ident.CheckName(name); err != nil {
		return "", fmt.Errorf("csdf.Parser.parseName: line %d, col %d: %w", line, col, err)
	}
	return name, nil
}

// parseDrawnName reads a name written in a line of a state, as PlantUML
// draws it: up to a space or a ";", the ";" of a character reference but
// part of it (docs/SYNTAX.md, Text as PlantUML draws it).
func (p *sourceParser) parseDrawnName() (string, error) {
	line, col, start := p.line, p.col, p.pos
	for !p.isAtEnd() && !strings.ContainsRune(" \t;\r\n", rune(p.peek())) {
		for range max(creole.ReferenceLen(p.input[p.pos:]), 1) {
			p.advance()
		}
	}
	name, err := creole.Plain(p.input[start:p.pos], creole.InStateLine)
	if err != nil {
		return "", fmt.Errorf("csdf.Parser.parseDrawnName: line %d, col %d: %w", line, col, err)
	}
	if err := ident.CheckName(name); err != nil {
		return "", fmt.Errorf("csdf.Parser.parseDrawnName: line %d, col %d: %w", line, col, err)
	}
	return name, nil
}

// parseUntilSemicolon reads a clause or an event up to ";", the separator
// of segments or the end of the line.
func (p *sourceParser) parseUntilSemicolon() (string, error) {
	return p.parseText(true, ';', '\n')
}

// parseUntilNewline reads a clause up to the separator of segments or the
// end of the line.
func (p *sourceParser) parseUntilNewline() (string, error) {
	return p.parseText(true, '\n')
}

func (p *sourceParser) parseUntil(stops ...byte) (string, error) {
	return p.parseText(false, stops...)
}

// parseText reads text up to one of stops, or, when separated, up to the
// separator of segments.
func (p *sourceParser) parseText(separated bool, stops ...byte) (string, error) {
	var result strings.Builder
	var lastWritten byte

	for !p.isAtEnd() && !p.stopsAt(stops, result.String()) && !(separated && p.peekString(segmentSeparator)) {
		if p.peekString("/'") {
			needsSeparator := result.Len() > 0 && lastWritten != ' ' && lastWritten != '\t' && lastWritten != '\r' && lastWritten != '\n'
			if err := p.skipBlockComment(); err != nil {
				return "", fmt.Errorf("csdf.Parser.parseUntil: %w", err)
			}
			if needsSeparator && !p.isAtEnd() && !containsByte(stops, p.peek()) &&
				p.peek() != ' ' && p.peek() != '\t' && p.peek() != '\r' && p.peek() != '\n' {
				result.WriteByte(' ')
				lastWritten = ' '
			}
			continue
		}

		// A decimal character reference is one character PlantUML draws,
		// so its ";" ends nothing; a reference to a ";" that would end the
		// part is refused, as the ";" PlantUML draws ends it.
		if n := creole.ReferenceLen(p.input[p.pos:]); n > 0 {
			if containsByte(stops, ';') && endsPart(p.input[p.pos:p.pos+n], result.String()) {
				return "", &ParseError{Line: p.line, err: fmt.Errorf("line %d, col %d: %q is a ; that ends the part: write ;", p.line, p.col, p.input[p.pos:p.pos+n])}
			}
			for range n {
				result.WriteByte(p.peek())
				p.advance()
			}
			lastWritten = ';'
			continue
		}

		c := p.peek()
		result.WriteByte(c)
		p.advance()
		lastWritten = c

		// PlantUML reads \\ as a backslash before what follows it, so
		// \\n is no separator. A ";" after an odd number of backslashes
		// PlantUML draws is part of the clause rather than the end of it
		// (docs/SYNTAX.md). A clause language's quotes are not the tools',
		// so they protect nothing.
		if c == '\\' && !p.isAtEnd() && p.peek() == '\\' {
			result.WriteByte(p.peek())
			p.advance()
		}
	}
	return strings.TrimSpace(result.String()), nil
}

// stopsAt tells whether parseText, having read written, stops at the next
// byte: one of stops, but a ";" that ends no part (endsPart).
func (p *sourceParser) stopsAt(stops []byte, written string) bool {
	c := p.peek()
	if !containsByte(stops, c) {
		return false
	}
	return c != ';' || endsPart(";", written)
}

func (p *sourceParser) peekRune() rune {
	r, _ := p.peekRuneSize()
	return r
}

func (p *sourceParser) peekRuneSize() (rune, int) {
	if p.isAtEnd() {
		return 0, 0
	}
	return utf8.DecodeRuneInString(p.input[p.pos:])
}

// probe is a copy of p that reads ahead without moving p or adding to
// what p has read.
func (p *sourceParser) probe() *sourceParser {
	probe := *p
	probe.sink = &[]cst.Element{}
	return &probe
}

func (p *sourceParser) isEdge() (bool, error) {
	probe := p.probe()
	_, err := probe.parseID()
	if err != nil {
		return false, nil
	}
	if err := probe.skipInlineTrivia(); err != nil {
		return false, fmt.Errorf("csdf.Parser.isEdge: %w", err)
	}
	return probe.peekString("-->"), nil
}

func (p *sourceParser) isEndEdge() (bool, error) {
	probe := p.probe()
	_, err := probe.parseID()
	if err != nil {
		return false, nil
	}
	if err := probe.skipInlineTrivia(); err != nil {
		return false, fmt.Errorf("csdf.Parser.isEndEdge: %w", err)
	}
	if !probe.expectString("-->") {
		return false, nil
	}
	if err := probe.skipInlineTrivia(); err != nil {
		return false, fmt.Errorf("csdf.Parser.isEndEdge: %w", err)
	}
	return probe.peekString(core.Pseudo), nil
}

func (p *sourceParser) isStateVar() (bool, error) {
	probe := p.probe()
	if _, err := probe.parseID(); err != nil {
		return false, nil
	}
	if err := probe.skipInlineTrivia(); err != nil {
		return false, fmt.Errorf("csdf.Parser.isStateVar: %w", err)
	}
	return probe.peek() == ':', nil
}

func (p *sourceParser) peek() byte {
	if p.isAtEnd() {
		return 0
	}
	return p.input[p.pos]
}

// advance moves past one byte; the column counts code points, so a byte
// that continues one does not move it.
func (p *sourceParser) advance() byte {
	if p.isAtEnd() {
		return 0
	}
	c := p.input[p.pos]
	p.pos++
	switch {
	case c == '\n':
		p.line++
		p.col = 1
	case utf8.RuneStart(c):
		p.col++
	}
	return c
}

func (p *sourceParser) isAtEnd() bool {
	return p.pos >= len(p.input)
}

func (p *sourceParser) expectChar(expected byte) bool {
	if p.isAtEnd() || p.peek() != expected {
		return false
	}
	p.advance()
	return true
}

func (p *sourceParser) expectString(expected string) bool {
	if p.pos+len(expected) > len(p.input) {
		return false
	}
	if p.input[p.pos:p.pos+len(expected)] != expected {
		return false
	}
	for i := 0; i < len(expected); i++ {
		p.advance()
	}
	return true
}

// expectKeyword reads the word expected when it is the whole of the next
// word: no name rune follows it.
func (p *sourceParser) expectKeyword(expected string) bool {
	end := p.pos + len(expected)
	if end > len(p.input) || p.input[p.pos:end] != expected {
		return false
	}
	if r, _ := utf8.DecodeRuneInString(p.input[end:]); end < len(p.input) && ident.IsRune(r) {
		return false
	}
	return p.expectString(expected)
}

func (p *sourceParser) peekString(expected string) bool {
	if p.pos+len(expected) > len(p.input) {
		return false
	}
	return p.input[p.pos:p.pos+len(expected)] == expected
}

// skipTrivia moves past whitespace, comments, CSDF-IGNORE regions and
// CSDF-OBSERVE lines, adding all but whitespace to the body being read.
func (p *sourceParser) skipTrivia() error {
	for {
		for !p.isAtEnd() && (p.peek() == ' ' || p.peek() == '\t' || p.peek() == '\n' || p.peek() == '\r') {
			p.advance()
		}
		if p.peekString("/'") {
			if err := p.skipBlockComment(); err != nil {
				return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
			}
			continue
		}
		if p.peek() == '\'' {
			if p.lineCommentBody() == cst.IgnoreBeginMarker {
				if err := p.skipIgnoreRegion(); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if body, ok := p.markerBody(cst.ObserveMarker); ok {
				if err := p.readObserve(body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if body, ok := p.markerBody(cst.RepresentationsMarker); ok {
				if err := p.readRepresentations(body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if p.probing {
				p.readLineComment()
				continue
			}
			if body, ok := p.markerBody(cst.PostModeMarker); ok {
				if err := p.readPostMode(body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if body, ok := p.markerBody(cst.LanguageMarker); ok {
				if err := p.readLanguage(body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if body, ok := p.lintDisableBody(); ok {
				p.readLintDisable(body)
				continue
			}
			if body, ok := p.markerBody(cst.InputsMarker); ok {
				if err := p.readInputs(body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if body, ok := p.markerBody(cst.UnchangedMarker); ok {
				if err := p.readTextDirective(cst.UnchangedMarker, body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if body, ok := p.markerBody(cst.CopiesMarker); ok {
				if err := p.readTextDirective(cst.CopiesMarker, body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if body, ok := p.markerBody(cst.ReadsMarker); ok {
				if err := p.readTextDirective(cst.ReadsMarker, body); err != nil {
					return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
				}
				continue
			}
			if err := p.refuseRetiredHint(); err != nil {
				return fmt.Errorf("csdf.Parser.skipTrivia: %w", err)
			}
			p.readLineComment()
			continue
		}
		return nil
	}
}

// readLineComment reads the line comment at the current position.
func (p *sourceParser) readLineComment() {
	at := p.here()
	end := p.pos + 1
	for end < len(p.input) && p.input[end] != '\n' {
		end++
	}
	*p.sink = append(*p.sink, &cst.CommentSyntax{Pos: at, Text: strings.TrimRight(p.input[p.pos+1:end], " \t\r")})
	p.skipLine()
}

// lineCommentBody returns the trimmed text of the line comment at the current
// position (the leading "'" excluded). The Parser is not advanced.
func (p *sourceParser) lineCommentBody() string {
	end := p.pos + 1
	for end < len(p.input) && p.input[end] != '\n' {
		end++
	}
	return strings.TrimSpace(p.input[p.pos+1 : end])
}

// markerBody is the text after the marker of the line comment at the
// current position, the marker followed by a tab or a space; ok is false
// for a line comment the marker does not start. The Parser is not advanced.
func (p *sourceParser) markerBody(marker string) (body string, ok bool) {
	end := p.pos
	for end < len(p.input) && p.input[end] != '\n' {
		end++
	}
	return markerBodyOf(p.input[p.pos:end], marker)
}

// retiredHints maps each spelling the parser refuses to the hint directive
// written in its place.
var retiredHints = map[string]string{
	"CSDF-UNCHANGED": cst.UnchangedMarker,
	"CSDF-COPIES":    cst.CopiesMarker,
}

// refuseRetiredHint is an error naming the hint directive to write when
// the line comment at the current position starts with a retired spelling.
func (p *sourceParser) refuseRetiredHint() error {
	for retired, hint := range retiredHints {
		if _, ok := p.markerBody(retired); ok {
			return fmt.Errorf("the %s line at line %d: write %s", retired, p.line, hint)
		}
	}
	return nil
}

// readTextDirective reads body, the rest of a CSDF-HINT-UNCHANGED, a
// CSDF-HINT-COPIES or a CSDF-HINT-READS line, as marker says, at the
// current position, its body kept as written.
func (p *sourceParser) readTextDirective(marker, body string) error {
	at := p.here()
	d, rest, err := p.directiveOf(marker, body)
	if err != nil {
		return err
	}
	text := strings.TrimRight(rest, " \t\r")
	switch marker {
	case cst.UnchangedMarker:
		*p.sink = append(*p.sink, &cst.UnchangedSyntax{Pos: at, Directive: d, Text: text})
	case cst.CopiesMarker:
		*p.sink = append(*p.sink, &cst.CopiesSyntax{Pos: at, Directive: d, Text: text})
	case cst.ReadsMarker:
		*p.sink = append(*p.sink, &cst.ReadsSyntax{Pos: at, Directive: d, Text: text})
	default:
		return fmt.Errorf("the %s line at line %d is no hint line", marker, p.line)
	}
	p.skipLine()
	return nil
}

// markerBodyOf is the text after the marker of line, a line comment the
// marker followed by a tab or a space starts; ok is false for any other
// line.
func markerBodyOf(line, marker string) (body string, ok bool) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(line, " \t"), "'")
	if !ok {
		return "", false
	}
	rest = strings.TrimLeft(rest, " \t")
	rest, ok = strings.CutPrefix(rest, marker)
	if !ok || rest == "" || (rest[0] != ' ' && rest[0] != '\t') {
		return "", false
	}
	return rest, true
}

// readObserve reads body, the rest of an observe line at the current
// position, as a view or a variable, and consumes the line.
func (p *sourceParser) readObserve(body string) error {
	at := p.here()
	o, err := parseObserve(strings.TrimRight(body, " \t\r"), at)
	if err != nil {
		return err
	}
	*p.sink = append(*p.sink, o)
	p.skipLine()
	return nil
}

// parseObserve reads the body of an observe line, written at pos:
// "<view> = <state>, …", "<view> =" for a view of no state, or
// "<variable>", separated by tabs and spaces only.
func parseObserve(body string, pos cst.Pos) (*cst.ObserveSyntax, error) {
	name, states, isView := strings.Cut(body, "=")
	name = strings.Trim(name, " \t")
	if err := ident.Check(name); err != nil {
		return nil, fmt.Errorf("the CSDF-OBSERVE line at line %d: expected \"<view> = <state>, …\" or \"<variable>\": %w", pos.Line, err)
	}
	o := &cst.ObserveSyntax{Pos: pos, Name: name, View: isView}
	if !isView {
		return o, nil
	}
	o.States = []string{}
	if strings.Trim(states, " \t") == "" {
		return o, nil
	}
	for _, s := range strings.Split(states, ",") {
		s = strings.Trim(s, " \t")
		if err := ident.Check(s); err != nil {
			return nil, fmt.Errorf("the CSDF-OBSERVE line at line %d: the view %s: expected a state: %w", pos.Line, name, err)
		}
		o.States = append(o.States, s)
	}
	return o, nil
}

// readPostMode reads body, the rest of a post mode line at the current
// position: predicate or next-state-func.
func (p *sourceParser) readPostMode(body string) error {
	at := p.here()
	d, body, err := p.directiveOf(cst.PostModeMarker, body)
	if err != nil {
		return err
	}
	mode := strings.Trim(body, " \t\r")
	if mode != PostModePredicate && mode != PostModeNextStateFunc {
		return fmt.Errorf("the CSDF-POST-MODE line at line %d: expected %s or %s, not %q", at.Line, PostModePredicate, PostModeNextStateFunc, mode)
	}
	*p.sink = append(*p.sink, &cst.PostModeSyntax{Pos: at, Directive: d, Mode: mode})
	p.skipLine()
	return nil
}

// readLanguage reads body, the rest of a language line at the current
// position: the language of the glue that rendered the diagram's markers
// and the version of its marker spellings (docs/NO_BUILTIN_SYNTAX.md, The
// language of a CSDF).
func (p *sourceParser) readLanguage(body string) error {
	at := p.here()
	d, body, err := p.directiveOf(cst.LanguageMarker, body)
	if err != nil {
		return err
	}
	words := strings.Fields(body)
	if len(words) != 2 {
		return fmt.Errorf("the CSDF-LANGUAGE line at line %d: expected \"<name> <version>\", not %q", at.Line, strings.Trim(body, " \t\r"))
	}
	if err := ident.Check(words[0]); err != nil {
		return fmt.Errorf("the CSDF-LANGUAGE line at line %d: the name: %w", at.Line, err)
	}
	*p.sink = append(*p.sink, &cst.LanguageSyntax{Pos: at, Directive: d, Name: words[0], Version: words[1]})
	p.skipLine()
	return nil
}

// lintDisableBody is the rest of the line after the marker when the line
// comment at the current position is a lint disable line, "" when the line
// holds the marker alone.
func (p *sourceParser) lintDisableBody() (string, bool) {
	end := p.pos
	for end < len(p.input) && p.input[end] != '\n' {
		end++
	}
	line := p.input[p.pos:end]
	if body, ok := markerBodyOf(line, cst.LintDisableMarker); ok {
		return body, true
	}
	rest, ok := strings.CutPrefix(strings.TrimLeft(line, " \t"), "'")
	return "", ok && strings.Trim(rest, " \t\r") == cst.LintDisableMarker
}

// readLintDisable reads body, the rest of a lint disable line at the
// current position: the rule it names and its reason, the rest of the
// line, either "" when not written. csdflint, not the parser, judges them
// (docs/SYNTAX.md).
func (p *sourceParser) readLintDisable(body string) {
	body = strings.Trim(body, " \t\r")
	rule, reason := body, ""
	if i := strings.IndexAny(body, " \t"); i >= 0 {
		rule, reason = body[:i], strings.TrimLeft(body[i:], " \t")
	}
	*p.sink = append(*p.sink, &cst.LintDisableSyntax{Pos: p.here(), Rule: rule, Reason: reason})
	p.skipLine()
}

// readInputs reads body, the rest of an inputs line at the current
// position, and consumes the line.
func (p *sourceParser) readInputs(body string) error {
	at := p.here()
	d, body, err := p.directiveOf(cst.InputsMarker, body)
	if err != nil {
		return err
	}
	i, err := parseInputs(strings.TrimRight(body, " \t\r"), at)
	if err != nil {
		return err
	}
	i.Directive = d
	*p.sink = append(*p.sink, i)
	p.skipLine()
	return nil
}

// parseInputs reads the body of an inputs line, written at pos:
// "<channel> = <function>; <position>, …", separated by tabs and spaces only.
func parseInputs(body string, pos cst.Pos) (*cst.InputsSyntax, error) {
	const want = "expected \"<channel> = <function>; <position>, …\""
	channel, rest, ok := strings.Cut(body, "=")
	if !ok {
		return nil, fmt.Errorf("the CSDF-INPUTS line at line %d: %s", pos.Line, want)
	}
	function, positions, ok := strings.Cut(rest, ";")
	if !ok {
		return nil, fmt.Errorf("the CSDF-INPUTS line at line %d: %s", pos.Line, want)
	}
	i := &cst.InputsSyntax{Pos: pos, Channel: strings.Trim(channel, " \t"), Function: strings.Trim(function, " \t")}
	if err := ident.Check(i.Channel); err != nil {
		return nil, fmt.Errorf("the CSDF-INPUTS line at line %d: the channel: %w", pos.Line, err)
	}
	if err := ident.Check(i.Function); err != nil {
		return nil, fmt.Errorf("the CSDF-INPUTS line at line %d: the function: %w", pos.Line, err)
	}
	for _, s := range strings.Split(positions, ",") {
		s = strings.Trim(s, " \t")
		n, err := position(s)
		if err != nil {
			return nil, fmt.Errorf("the CSDF-INPUTS line at line %d: expected a position, a number from 1, not %q", pos.Line, s)
		}
		i.Positions = append(i.Positions, n)
	}
	return i, nil
}

// position reads s as a position: a decimal number from 1, with no sign
// and no leading zero.
func position(s string) (int, error) {
	if s == "" || s[0] < '1' || s[0] > '9' {
		return 0, fmt.Errorf("no position")
	}
	return strconv.Atoi(s)
}

// skipIgnoreRegion reads the lines from the "' CSDF-IGNORE-BEGIN" marker
// (current position) through the matching "' CSDF-IGNORE-END" marker,
// inclusive, keeping the lines between them.
func (p *sourceParser) skipIgnoreRegion() error {
	at := p.here()
	region := &cst.IgnoreSyntax{Pos: at, Lines: []string{}}
	p.skipLine() // consume the begin-marker line
	for !p.isAtEnd() {
		start := p.pos
		for !p.isAtEnd() && (p.peek() == ' ' || p.peek() == '\t') {
			p.advance()
		}
		if p.peek() == '\'' && p.lineCommentBody() == cst.IgnoreEndMarker {
			p.skipLine() // consume the end-marker line
			*p.sink = append(*p.sink, region)
			return nil
		}
		p.skipLine()
		region.Lines = append(region.Lines, strings.TrimRight(p.input[start:p.pos], "\r\n"))
	}
	return fmt.Errorf("csdf.Parser.skipIgnoreRegion: unterminated CSDF-IGNORE region at line %d, col %d", at.Line, at.Col)
}

func (p *sourceParser) skipInlineTrivia() error {
	for {
		for !p.isAtEnd() && (p.peek() == ' ' || p.peek() == '\t') {
			p.advance()
		}
		if !p.peekString("/'") {
			return nil
		}
		if err := p.skipBlockComment(); err != nil {
			return fmt.Errorf("csdf.Parser.skipInlineTrivia: %w", err)
		}
	}
}

// skipBlockComment reads the block comment at the current position.
func (p *sourceParser) skipBlockComment() error {
	at := p.here()
	p.expectString("/'")
	start := p.pos
	for !p.isAtEnd() && !p.peekString("'/") {
		p.advance()
	}
	text := p.input[start:p.pos]
	if !p.expectString("'/") {
		return fmt.Errorf("csdf.Parser.skipBlockComment: unterminated block comment at line %d, col %d", at.Line, at.Col)
	}
	*p.sink = append(*p.sink, &cst.CommentSyntax{Pos: at, Text: text, Block: true})
	return nil
}

func (p *sourceParser) expectNewlines() bool {
	count := 0
	for !p.isAtEnd() && (p.peek() == '\n' || p.peek() == '\r') {
		if p.peek() == '\n' {
			count++
		}
		p.advance()
	}
	return count > 0
}

func (p *sourceParser) skipLine() {
	for !p.isAtEnd() && p.peek() != '\n' {
		p.advance()
	}
	if !p.isAtEnd() {
		p.advance()
	}
}

// noteSides are the sides a note may be anchored on.
var noteSides = []string{"left", "right", "top", "bottom"}

// parseNote reads a note, floating ("note as <id>"), at a side of the
// diagram ("note <side>") or anchored ("note <side> of <state>"), and its
// lines up to "end note" (docs/SYNTAX.md, docs/PROMOTION.md).
func (p *sourceParser) parseNote() (*cst.NoteSyntax, error) {
	at := p.here()
	p.expectString("note")
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
	}
	note := &cst.NoteSyntax{Pos: at}
	if p.expectKeyword("as") {
		if err := p.skipInlineTrivia(); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
		}
		id, err := p.parseName()
		if err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
		}
		note.ID = id
	} else {
		for _, side := range noteSides {
			if p.expectKeyword(side) {
				note.Side = side
				break
			}
		}
		if note.Side == "" {
			return nil, fmt.Errorf("csdf.Parser.parseNote: expected \"as <id>\", \"<left|right|top|bottom>\" or \"<left|right|top|bottom> of <state>\" after note at line %d, col %d", p.line, p.col)
		}
		if err := p.skipInlineTrivia(); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
		}
		if !p.isAtEnd() && p.peek() != '\n' && p.peek() != '\r' {
			if !p.expectKeyword("of") {
				return nil, fmt.Errorf("csdf.Parser.parseNote: expected 'of' or a newline after the note's side at line %d, col %d", p.line, p.col)
			}
			if err := p.skipInlineTrivia(); err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
			}
			of, err := p.parseName()
			if err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
			}
			note.Of = of
		}
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
	}
	if !p.expectNewlines() {
		return nil, fmt.Errorf("csdf.Parser.parseNote: expected newline after the note's head at line %d, col %d", p.line, p.col)
	}

	directed, opened := false, false
	outer := p.sink
	p.sink = &note.Lines
	defer func() { p.sink = outer }()
	for {
		for !p.isAtEnd() && (p.peek() == ' ' || p.peek() == '\t') {
			p.advance()
		}
		if p.isAtEnd() {
			return nil, fmt.Errorf("csdf.Parser.parseNote: unterminated note at line %d, col %d", at.Line, at.Col)
		}
		lineAt := p.here()
		if p.peek() == '\'' {
			p.readLineComment()
			continue
		}
		rawStart := p.pos
		text, err := p.parseUntil('\n')
		if err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
		}
		raw := strings.TrimSuffix(p.input[rawStart:p.pos], "\r")
		endLine := p.line
		p.expectNewlines()
		switch {
		case text == "":
			continue
		case strings.HasPrefix(text, "end") && strings.TrimSpace(strings.TrimPrefix(text, "end")) == "note":
			return note, nil
		}
		if !opened {
			directed, opened = opensDirective(text), true
		}
		line, err := noteLine(lineAt, endLine, text, raw, directed, p.step2)
		if err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
		}
		if l, ok := cst.LabelOf(line); ok {
			if err := p.checkSegments(l.Name, lineAt.Line, len(l.Segments)); err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseNote: %w", err)
			}
		}
		note.Lines = append(note.Lines, line)
	}
}

// opensDirective reports whether a note line opens a directive.
func opensDirective(text string) bool {
	for _, w := range []string{"assume", "channel", "sync", "constrain"} {
		if text == w || strings.HasPrefix(text, w+" ") {
			return true
		}
	}
	return false
}

var (
	syncRe       = regexp.MustCompile(`^sync\s+(` + ident.Pattern + `)\s*:\s*([^;]*?)\s*(?:;\s*(.*))?$`)
	syncTargetRe = regexp.MustCompile(`^(` + ident.Pattern + `)\((` + ident.Pattern + `)\)(?:\.(` + ident.Pattern + `))?$`)
)

// noteLine reads text, a line of a note written at pos as raw, comments
// and all: a directive when the note is directed, prose otherwise; its
// guard is read in the grammar of step 2 when step2. The segments of a
// directive are cut from raw, so that each is placed where it is written;
// the line ends on endLine, past where a block comment continues it.
func noteLine(pos cst.Pos, endLine int, text, raw string, directed, step2 bool) (cst.Element, error) {
	if directed && opensDirective(text) {
		if err := refuseEndingReferences(pos, raw); err != nil {
			return nil, err
		}
	}
	e, err := directive(pos, endLine, text, raw, directed, step2)
	if err != nil {
		return nil, err
	}
	if _, prose := e.(*cst.ProseSyntax); prose {
		return e, nil
	}
	// PlantUML draws the line whole, so a marker may close in another part
	// of it than its own, as the parts are read alone.
	if _, err := creole.Plain(strings.TrimSpace(stripBlockComments(raw)), creole.NoteLine); err != nil {
		return nil, fmt.Errorf("line %d: %w", pos.Line, err)
	}
	return e, nil
}

// directive is the line of a note noteLine reads, its parts each read alone.
func directive(pos cst.Pos, endLine int, text, raw string, directed, step2 bool) (cst.Element, error) {
	if !directed || !opensDirective(text) {
		return &cst.ProseSyntax{Pos: pos, Text: text}, nil
	}
	word, rest, _ := strings.Cut(text, " ")
	rest = strings.TrimSpace(rest)
	pieces := splitSegments(pos, raw)
	switch word {
	case "assume":
		return assumeSyntax(pos, endLine, pieces)
	case "channel":
		if len(pieces) > 1 {
			return nil, fmt.Errorf("unexpected '%s' in channel type at line %d, col %d", segmentSeparator, pieces[1].Line, pieces[1].Col)
		}
		if err := pieces[0].refuseSemicolonAfter(-1, "channel type"); err != nil {
			return nil, err
		}
		rest, err := drawnInNote(pos, rest)
		if err != nil {
			return nil, err
		}
		return channelSyntax(pos, rest), nil
	case "sync":
		return syncSyntax(pos, endLine, pieces, step2)
	}
	return constrainSyntax(pos, endLine, pieces, step2)
}

// endsPart tells whether semicolon, a ";" or a reference to one, written
// in the label of an edge after written, ends a part of the label: unless
// an odd number of the backslashes PlantUML draws of written is before it,
// which makes it a clause's escaped ";" (docs/SYNTAX.md).
func endsPart(semicolon, written string) bool {
	if drawn, err := creole.Plain(semicolon, creole.InNoteLine); err != nil || drawn != ";" {
		return false
	}
	return creole.TrailingBackslashes(written, creole.InLabel)%2 == 0
}

// endsNotePart tells whether a ";" written in a line of a note after
// written ends a part of the line, as endsPart does in a label: PlantUML
// draws \\ in a note as two backslashes.
func endsNotePart(written string) bool {
	return creole.TrailingBackslashes(written, creole.InNoteLine)%2 == 0
}

// refuseEndingReferences refuses a reference to a ";" in raw, a directive
// of a note written at pos, that would end a part: the ";" PlantUML draws
// ends it, so it is written as a ";".
func refuseEndingReferences(pos cst.Pos, raw string) error {
	for i := 0; i < len(raw); i++ {
		n := creole.ReferenceLen(raw[i:])
		if n == 0 {
			continue
		}
		if drawn, _ := creole.Plain(raw[i:i+n], creole.InNoteLine); drawn == ";" && endsNotePart(raw[:i]) {
			return fmt.Errorf("line %d: %q is a ; that ends the part: write ;", pos.Line, raw[i:i+n])
		}
		i += n - 1
	}
	return nil
}

// drawnInNote is text, a piece of a directive of a note written at pos,
// as PlantUML draws it (docs/SYNTAX.md, Text as PlantUML draws it).
func drawnInNote(pos cst.Pos, text string) (string, error) {
	drawn, err := creole.Plain(text, creole.InNoteLine)
	if err != nil {
		return "", fmt.Errorf("line %d: %w", pos.Line, err)
	}
	return drawn, nil
}

// assumeSyntax reads an assume, "assume <text>", a later segment "<text>"
// each, written at pos as pieces.
func assumeSyntax(pos cst.Pos, endLine int, pieces []segmentPiece) (*cst.AssumeSyntax, error) {
	a := &cst.AssumeSyntax{Pos: pos, EndLine: endLine}
	for i, piece := range pieces {
		// An assume holds no second clause, as a start edge holds no guard.
		if err := piece.refuseSemicolonAfter(-1, "assume"); err != nil {
			return nil, err
		}
		at, text := piece.Pos, piece.Text()
		if i == 0 {
			rest := strings.TrimLeft(strings.TrimPrefix(piece.Raw, "assume"), " \t")
			at, text = piece.posOf(len(piece.Raw)-len(rest)), stripBlockComments(rest)
		}
		text, err := drawnInNote(at, strings.TrimSpace(text))
		if err != nil {
			return nil, err
		}
		a.Segments = append(a.Segments, cst.TextSegmentSyntax{Pos: at, Text: text})
	}
	return a, nil
}

// channelSyntax reads what follows "channel ", written at pos.
func channelSyntax(pos cst.Pos, text string) *cst.ChannelSyntax {
	name, written, hasTypes := strings.Cut(text, ":")
	c := &cst.ChannelSyntax{Pos: pos, Text: text, Name: strings.TrimSpace(name), Fields: []string{}}
	if !hasTypes {
		return c
	}
	for _, f := range splitFieldTypes(written) {
		c.Fields = append(c.Fields, strings.TrimSpace(f))
	}
	return c
}

// syncSyntax reads a sync directive, "sync <event> : <map>(<id>)[.<event>],
// … [; guard]", a later segment "; guard" each, written at pos as pieces.
func syncSyntax(pos cst.Pos, endLine int, pieces []segmentPiece, step2 bool) (*cst.SyncSyntax, error) {
	head, _, _ := pieces[0].cutSemicolon()
	text, err := drawnInNote(pos, strings.TrimSpace(head))
	if err != nil {
		return nil, err
	}
	m := syncRe.FindStringSubmatch(text)
	if m == nil {
		return nil, fmt.Errorf("line %d: %q: expected \"sync <event> : <map>(<id>), … ; <guard>\"", pos.Line, text)
	}
	s := &cst.SyncSyntax{Pos: pos, Event: m[1], EndLine: endLine}
	for _, t := range strings.Split(m[2], ",") {
		tm := syncTargetRe.FindStringSubmatch(strings.TrimSpace(t))
		if tm == nil {
			return nil, fmt.Errorf("line %d: sync %s: %q: expected map(id) or map(id).event", pos.Line, m[1], strings.TrimSpace(t))
		}
		s.Targets = append(s.Targets, cst.SyncTargetSyntax{Map: tm[1], ID: tm[2], Event: tm[3]})
	}
	segments, err := guardSegments("sync", pos, pieces, step2)
	if err != nil {
		return nil, fmt.Errorf("sync %s: %w", m[1], err)
	}
	s.Segments = segments
	return s, nil
}

// constrainSyntax reads a constrain, "constrain <event> ; <guard>", a later
// segment "; guard" each, written at pos as pieces.
func constrainSyntax(pos cst.Pos, endLine int, pieces []segmentPiece, step2 bool) (*cst.ConstrainSyntax, error) {
	head, _, _ := pieces[0].cutSemicolon()
	_, event, _ := strings.Cut(strings.TrimSpace(head), " ")
	event, err := drawnInNote(pos, strings.TrimSpace(event))
	if err != nil {
		return nil, err
	}
	e, err := eventSyntax(pos, event)
	if err != nil {
		return nil, fmt.Errorf("line %d: constrain %s: %w", pos.Line, event, err)
	}
	segments, err := guardSegments("constrain", pos, pieces, step2)
	if err != nil {
		return nil, fmt.Errorf("constrain %s: %w", event, err)
	}
	return &cst.ConstrainSyntax{Pos: pos, Event: e, Segments: segments, EndLine: endLine}, nil
}

// guardSegments is the segments of a directive written at pos as pieces,
// each a guard after a ";": the first segment is placed at its ";", or at
// the end of its piece when it writes none, a later one at its separator.
// None when the directive writes neither a guard nor a separator.
func guardSegments(kind string, pos cst.Pos, pieces []segmentPiece, step2 bool) ([]cst.SegmentSyntax, error) {
	_, guard, at := pieces[0].cutSemicolon()
	if at < 0 && len(pieces) == 1 {
		return nil, nil
	}
	first := cst.SegmentSyntax{Pos: pieces[0].posOf(len(strings.TrimRight(pieces[0].Raw, " \t")))}
	if at >= 0 {
		if err := pieces[0].refuseSemicolonAfter(at, kind+" guard"); err != nil {
			return nil, err
		}
		first.Pos = pieces[0].posOf(at)
		g, err := clauseAt(pieces[0].clausePos(at), pos.Line, "guard", strings.TrimSpace(guard), step2, &creole.InNoteLine)
		if err != nil {
			return nil, err
		}
		first.Guard = g
	}
	segments := []cst.SegmentSyntax{first}
	for _, piece := range pieces[1:] {
		head, guard, at := piece.cutSemicolon()
		if at < 0 || strings.TrimSpace(head) != "" {
			return nil, fmt.Errorf("line %d: expected ';' after the separator %s at col %d", pos.Line, segmentSeparator, piece.Pos.Col)
		}
		if err := piece.refuseSemicolonAfter(at, kind+" guard"); err != nil {
			return nil, err
		}
		g, err := clauseAt(piece.clausePos(at), pos.Line, "guard", strings.TrimSpace(guard), step2, &creole.InNoteLine)
		if err != nil {
			return nil, err
		}
		segments = append(segments, cst.SegmentSyntax{Pos: piece.Pos, Guard: g})
	}
	return segments, nil
}

// segmentPiece is a piece of a line of a note directive between
// separators, as written, Raw, comments and all, and Pos, where it starts:
// the line's start for the first, the separator before it for a later one,
// which Raw does not hold.
type segmentPiece struct {
	cst.Pos
	Raw string
	// skip is the bytes of Raw before its text: the separator's.
	skip int
}

// Text is the piece without its separator and with its block comments
// read as parseText reads them.
func (s segmentPiece) Text() string { return stripBlockComments(s.Raw[s.skip:]) }

// posOf is the position of the byte at offset in Raw.
func (s segmentPiece) posOf(offset int) cst.Pos { return posAfter(s.Pos, s.Raw[:offset]) }

// posAfter is the position text ends at, written from pos: a block comment
// in it may hold line breaks.
func posAfter(pos cst.Pos, text string) cst.Pos {
	before, last, broken := cutLast(text, "\n")
	if !broken {
		return cst.Pos{Line: pos.Line, Col: pos.Col + utf8.RuneCountInString(text)}
	}
	return cst.Pos{Line: pos.Line + strings.Count(before, "\n") + 1, Col: 1 + utf8.RuneCountInString(last)}
}

// cutLast cuts s around the last sep in it.
func cutLast(s, sep string) (before, after string, found bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

// clausePos is where the clause after the ";" at offset in Raw starts, as
// an edge's clause is placed: past the ";" and the blanks after it.
func (s segmentPiece) clausePos(at int) cst.Pos {
	rest := s.Raw[at+1:]
	return s.posOf(len(s.Raw) - len(strings.TrimLeft(rest, " \t")))
}

// refuseSemicolonAfter refuses a ";" in Raw after the offset at, in what,
// as the grammar holds none there; at is -1 to refuse any.
func (s segmentPiece) refuseSemicolonAfter(at int, what string) error {
	next := scanRaw(s.Raw, at+1, func(i int) bool { return s.Raw[i] == ';' && endsNotePart(s.Raw[at+1:i]) })
	if next < 0 {
		return nil
	}
	p := s.posOf(next)
	return fmt.Errorf("unexpected ';' in %s at line %d, col %d", what, p.Line, p.Col)
}

// cutSemicolon cuts the text of s at its first ";" outside a block comment
// and not escaped: the text before it, the text after it, and its offset
// in Raw, -1 when none.
func (s segmentPiece) cutSemicolon() (before, after string, at int) {
	at = scanRaw(s.Raw, s.skip, func(i int) bool { return s.Raw[i] == ';' && endsNotePart(s.Raw[s.skip:i]) })
	if at < 0 {
		return s.Text(), "", -1
	}
	return stripBlockComments(s.Raw[s.skip:at]), stripBlockComments(s.Raw[at+1:]), at
}

// splitSegments is raw, a line of a note written at pos, split at each
// separator of segments (docs/REPRESENTATIONS.md, Segments).
func splitSegments(pos cst.Pos, raw string) []segmentPiece {
	var out []segmentPiece
	start, from := 0, 0
	for {
		at := scanRaw(raw, from, func(i int) bool { return strings.HasPrefix(raw[i:], segmentSeparator) })
		end := at
		if at < 0 {
			end = len(raw)
		}
		piece := segmentPiece{Pos: posAfter(pos, raw[:start]), Raw: raw[start:end]}
		if start > 0 {
			piece.skip = len(segmentSeparator)
		}
		out = append(out, piece)
		if at < 0 {
			return out
		}
		start, from = at, at+len(segmentSeparator)
	}
}

// scanRaw is the offset of the first byte of raw, from from, where stop
// holds, outside a block comment and not escaped by a backslash; -1 when
// none. "\\" is a backslash escaping nothing after it, "\;" a ";"
// that ends nothing, and so is the ";" of a decimal character reference
// (docs/SYNTAX.md).
func scanRaw(raw string, from int, stop func(int) bool) int {
	for i := from; i < len(raw); {
		switch {
		case strings.HasPrefix(raw[i:], `\\`):
			i += 2
		case creole.ReferenceLen(raw[i:]) > 0:
			// A decimal character reference is one character PlantUML
			// draws, so its ";" ends nothing.
			i += creole.ReferenceLen(raw[i:])
		case strings.HasPrefix(raw[i:], "/'"):
			end := strings.Index(raw[i+2:], "'/")
			if end < 0 {
				return -1
			}
			i += 2 + end + 2
		case stop(i):
			return i
		default:
			i++
		}
	}
	return -1
}

// stripBlockComments is raw with its block comments left out, a space in
// place of one between two characters that are no spaces, as parseText
// reads them.
func stripBlockComments(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if !strings.HasPrefix(raw[i:], "/'") {
			b.WriteByte(raw[i])
			i++
			continue
		}
		end := strings.Index(raw[i+2:], "'/")
		if end < 0 {
			break
		}
		i += 2 + end + 2
		written := b.String()
		if written != "" && !strings.ContainsAny(written[len(written)-1:], " \t") && i < len(raw) && !strings.ContainsAny(raw[i:i+1], " \t") {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// ParseChannelDecl reads what follows "channel " in a channel declaration
// written at line: "<name>" or "<name> : <type>.<type>…", one type per field.
func ParseChannelDecl(text string, line int) (ChannelDecl, error) {
	name, written, hasTypes := strings.Cut(text, ":")
	name = strings.TrimSpace(name)
	if name == "" {
		return ChannelDecl{}, fmt.Errorf("the channel declaration at line %d names no channel", line)
	}
	if err := ident.Check(name); err != nil {
		return ChannelDecl{}, fmt.Errorf("the channel declaration at line %d: expected \"<name> : <type>.<type>\": %w", line, err)
	}
	decl := ChannelDecl{Name: name, Fields: []types.Type{}, Line: line}
	if !hasTypes {
		return decl, nil
	}
	for _, written := range splitFieldTypes(written) {
		t, err := types.Parse(strings.TrimSpace(written))
		if err != nil {
			return ChannelDecl{}, fmt.Errorf("the channel declaration of %s at line %d: %w", name, line, err)
		}
		decl.Fields = append(decl.Fields, t)
	}
	return decl, nil
}

// splitFieldTypes splits text at each . outside parentheses.
func splitFieldTypes(text string) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case '.':
			if depth == 0 {
				out = append(out, text[start:i])
				start = i + 1
			}
		}
	}
	return append(out, text[start:])
}

func (p *sourceParser) parseEndEdge() (*cst.EndEdgeSyntax, error) {
	at := p.here()
	src, err := p.parseName()
	if err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
	}

	if !p.expectString("-->") {
		return nil, fmt.Errorf("csdf.Parser.parseEndEdge: expected '-->' at line %d, col %d", p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
	}

	if !p.expectString(core.Pseudo) {
		return nil, fmt.Errorf("csdf.Parser.parseEndEdge: expected '%s' at line %d, col %d", core.Pseudo, p.line, p.col)
	}
	if err := p.skipInlineTrivia(); err != nil {
		return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
	}

	edge := &cst.EndEdgeSyntax{Pos: at, Src: src}
	if p.expectChar(':') {
		if err := p.skipInlineTrivia(); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
		}
		for {
			segAt := p.here()
			if len(edge.Segments) > 0 {
				p.expectString(segmentSeparator)
				if err := p.skipInlineTrivia(); err != nil {
					return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
				}
			}
			guard, err := p.parseClause(at.Line, "guard", p.parseUntilSemicolon, labelStart(len(edge.Segments)))
			if err != nil {
				return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
			}
			edge.Segments = append(edge.Segments, cst.SegmentSyntax{Pos: segAt, Guard: guard})
			if p.peek() == ';' {
				return nil, fmt.Errorf("csdf.Parser.parseEndEdge: unexpected ';' in end edge guard at line %d, col %d", p.line, p.col)
			}
			if !p.peekString(segmentSeparator) {
				break
			}
		}
		if err := p.checkSegments("label", at.Line, len(edge.Segments)); err != nil {
			return nil, fmt.Errorf("csdf.Parser.parseEndEdge: %w", err)
		}
	}

	edge.EndLine = p.line
	if !p.expectNewlines() {
		return nil, fmt.Errorf("csdf.Parser.parseEndEdge: expected newline after end edge declaration at line %d, col %d", p.line, p.col)
	}
	return edge, nil
}

func containsByte(values []byte, target byte) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
