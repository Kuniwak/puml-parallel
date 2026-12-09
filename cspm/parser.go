package cspm

import (
	"fmt"
	"io"
)

// ParseError is a parse failure at a position in the source, which its
// message already says; Line and Col carry it apart from the prose too.
type ParseError struct {
	Line int
	Col  int
	err  error
}

func (e *ParseError) Error() string { return e.err.Error() }

func (e *ParseError) Unwrap() error { return e.err }

// errorAt is the error the message format says, at pos, which the message
// ends with.
func errorAt(pos Pos, format string, args ...any) *ParseError {
	where := fmt.Sprintf(" at line %d, col %d", pos.Line, pos.Col)
	return &ParseError{Line: pos.Line, Col: pos.Col, err: fmt.Errorf(format+where, args...)}
}

// Parse reads the syntax tree of the script in source, nothing of its
// meaning read; path is the file source was read from, "" when it is not
// known.
func Parse(path string, source io.Reader) (*Script, error) {
	text, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("cspm.Parse: %w", err)
	}
	toks, err := lex(string(text))
	if err != nil {
		return nil, fmt.Errorf("cspm.Parse: %w", err)
	}
	p := &parser{toks: toks}
	decls, err := p.script()
	if err != nil {
		return nil, fmt.Errorf("cspm.Parse: %w", err)
	}
	return &Script{Path: path, Decls: decls}, nil
}

type parser struct {
	toks []token
	i    int
}

func (p *parser) peek() token { return p.toks[p.i] }

func (p *parser) take() token {
	t := p.toks[p.i]
	if t.kind != tokenEOF {
		p.i++
	}
	return t
}

func (p *parser) at(text string) bool {
	t := p.peek()
	return t.kind != tokenEOF && t.text == text
}

func describe(t token) string {
	if t.kind == tokenEOF {
		return "the end of the script"
	}
	return fmt.Sprintf("%q", t.text)
}

func (p *parser) expect(text string) (token, error) {
	t := p.take()
	if t.kind == tokenEOF || t.text != text {
		return t, errorAt(t.Pos, "expected %q, found %s", text, describe(t))
	}
	return t, nil
}

func (p *parser) ident() (Ident, error) {
	t := p.take()
	if t.kind != tokenIdent || isKeyword(t.text) {
		return Ident{}, errorAt(t.Pos, "expected a name, found %s", describe(t))
	}
	return Ident{Pos: t.Pos, Name: t.text}, nil
}

// keywords are the words that name nothing.
var keywords = map[string]bool{"channel": true, "assert": true, "STOP": true, "SKIP": true}

func isKeyword(s string) bool { return keywords[s] }

func (p *parser) script() ([]Decl, error) {
	var decls []Decl
	for p.peek().kind != tokenEOF {
		d, err := p.decl()
		if err != nil {
			return nil, err
		}
		decls = append(decls, d)
	}
	return decls, nil
}

func (p *parser) decl() (Decl, error) {
	t := p.take()
	switch t.text {
	case "channel":
		return p.channelDecl(t)
	case "assert":
		return p.assert(t)
	}
	if t.kind == tokenIdent && !isKeyword(t.text) && p.at("=") {
		p.take()
		body, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &Definition{Pos: t.Pos, Name: Ident{Pos: t.Pos, Name: t.text}, Body: body}, nil
	}
	return nil, errorAt(t.Pos, "expected a declaration, found %s", describe(t))
}

func (p *parser) channelDecl(kw token) (Decl, error) {
	names, err := p.idents()
	if err != nil {
		return nil, err
	}
	return &ChannelDecl{Pos: kw.Pos, Names: names}, nil
}

// models are the models of refinement, by the symbol that names each.
var models = map[string]Model{"[T=": ModelTraces, "[F=": ModelFailures, "[FD=": ModelFailuresDivergence}

func (p *parser) assert(kw token) (Decl, error) {
	spec, err := p.expr()
	if err != nil {
		return nil, err
	}
	t := p.take()
	model, ok := models[t.text]
	if t.kind != tokenSymbol || !ok {
		return nil, errorAt(t.Pos, "expected [T=, [F= or [FD=, found %s", describe(t))
	}
	impl, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &Assert{Pos: kw.Pos, Spec: spec, Model: model, Impl: impl}, nil
}

// idents reads "a, b, ...", one name at least.
func (p *parser) idents() ([]Ident, error) {
	var names []Ident
	for {
		n, err := p.ident()
		if err != nil {
			return nil, err
		}
		names = append(names, n)
		if !p.at(",") {
			return names, nil
		}
		p.take()
	}
}

// expr reads an expression, its operators bound as FDR binds them, the
// loosest first (docs/CSPM.md).
func (p *parser) expr() (Expr, error) { return p.hide() }

// hide reads "P \ A \ B ...", associated to the left.
func (p *parser) hide() (Expr, error) {
	l, err := p.interleave()
	if err != nil {
		return nil, err
	}
	for p.at("\\") {
		p.take()
		set, err := p.interleave()
		if err != nil {
			return nil, err
		}
		l = &Hide{Pos: l.Position(), Proc: l, Set: set}
	}
	return l, nil
}

func (p *parser) interleave() (Expr, error) { return p.leftAssoc(OpInterleave, p.parallel) }

// parallel reads "L [| A |] R" or "L [A || B] R", which do not associate:
// a second one is to be parenthesised.
func (p *parser) parallel() (Expr, error) {
	l, err := p.internalChoice()
	if err != nil {
		return nil, err
	}
	var par Expr
	switch {
	case p.at("[|"):
		p.take()
		sync, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("|]"); err != nil {
			return nil, err
		}
		r, err := p.internalChoice()
		if err != nil {
			return nil, err
		}
		par = &GenParallel{Pos: l.Position(), L: l, Sync: sync, R: r}
	case p.at("["):
		p.take()
		a, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("||"); err != nil {
			return nil, err
		}
		b, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("]"); err != nil {
			return nil, err
		}
		r, err := p.internalChoice()
		if err != nil {
			return nil, err
		}
		par = &AlphaParallel{Pos: l.Position(), L: l, A: a, B: b, R: r}
	default:
		return l, nil
	}
	if p.at("[|") || p.at("[") {
		return nil, errorAt(p.peek().Pos, "a parallel operator does not associate, so parenthesise one of the two")
	}
	return par, nil
}

func (p *parser) internalChoice() (Expr, error) {
	return p.leftAssoc(OpInternalChoice, p.externalChoice)
}

func (p *parser) externalChoice() (Expr, error) { return p.leftAssoc(OpExternalChoice, p.sequential) }

func (p *parser) sequential() (Expr, error) { return p.leftAssoc(OpSequential, p.prefix) }

// leftAssoc reads "e op e op ...", each e what operand reads, associated
// to the left.
func (p *parser) leftAssoc(op Op, operand func() (Expr, error)) (Expr, error) {
	l, err := operand()
	if err != nil {
		return nil, err
	}
	for p.at(string(op)) {
		p.take()
		r, err := operand()
		if err != nil {
			return nil, err
		}
		l = &Binary{Pos: l.Position(), Op: op, L: l, R: r}
	}
	return l, nil
}

// prefix reads "a -> P", which is right-associative.
func (p *parser) prefix() (Expr, error) {
	e, err := p.rename()
	if err != nil {
		return nil, err
	}
	if !p.at("->") {
		return e, nil
	}
	arrow := p.take()
	n, ok := e.(*Name)
	if !ok {
		return nil, errorAt(arrow.Pos, "expected an event before \"->\"")
	}
	proc, err := p.prefix()
	if err != nil {
		return nil, err
	}
	return &Prefix{Pos: n.Pos, Event: Ident{Pos: n.Pos, Name: n.Name}, Proc: proc}, nil
}

// rename reads "P [[ a <- b, ... ]] ...".
func (p *parser) rename() (Expr, error) {
	e, err := p.atom()
	if err != nil {
		return nil, err
	}
	for p.at("[[") {
		p.take()
		var pairs []RenamePair
		for {
			from, err := p.ident()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect("<-"); err != nil {
				return nil, err
			}
			to, err := p.ident()
			if err != nil {
				return nil, err
			}
			pairs = append(pairs, RenamePair{From: from, To: to})
			if !p.at(",") {
				break
			}
			p.take()
		}
		if _, err := p.expect("]]"); err != nil {
			return nil, err
		}
		e = &Rename{Pos: e.Position(), Proc: e, Pairs: pairs}
	}
	return e, nil
}

// set reads the rest of "{a, ...}", or of "{| a, ... |}" if closure, after
// its opening brace open.
func (p *parser) set(open token, closure bool) (Expr, error) {
	end := "}"
	if closure {
		end = "|}"
	}
	var events []Ident
	if !p.at(end) {
		var err error
		if events, err = p.idents(); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(end); err != nil {
		return nil, err
	}
	return &Set{Pos: open.Pos, Closure: closure, Events: events}, nil
}

// atom reads STOP, SKIP, a name or a parenthesised expression.
func (p *parser) atom() (Expr, error) {
	t := p.take()
	switch {
	case t.kind == tokenIdent && t.text == "STOP":
		return &Stop{Pos: t.Pos}, nil
	case t.kind == tokenIdent && t.text == "SKIP":
		return &Skip{Pos: t.Pos}, nil
	case t.kind == tokenIdent && !isKeyword(t.text):
		return &Name{Pos: t.Pos, Name: t.text}, nil
	case t.kind == tokenSymbol && (t.text == "{" || t.text == "{|"):
		return p.set(t, t.text == "{|")
	case t.kind == tokenSymbol && t.text == "(":
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(")"); err != nil {
			return nil, err
		}
		return &Paren{Pos: t.Pos, Expr: e}, nil
	}
	return nil, errorAt(t.Pos, "expected a process or a set, found %s", describe(t))
}
