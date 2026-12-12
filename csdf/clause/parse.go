package clause

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

const (
	toolPrefix = '@'
	holeSigil  = '$'
	escape     = '\\'
	conjSep    = " ∧ "
	// inputsSep separates the parts of @inputs, after a part that may be
	// empty (docs/NEXT_STATE_FUNCTIONS.md).
	inputsSep = " |"
	// escapable are the characters a backslash makes text; before anything
	// else a backslash is itself.
	escapable = `$∧;\()`
	// escapableStep2 are those of the grammar of step 2, @ among them.
	escapableStep2 = `$∧;@\()`
)

// Parse reads a clause (docs/SYNTAX.md, "Clauses"). The empty text is true,
// And{}.
func Parse(text string) (And, error) {
	f, err := parse(text, false)
	if err != nil {
		return And{}, fmt.Errorf("clause.Parse: %q: %w", text, err)
	}
	return f, nil
}

// ParseSyntax reads a clause as written (docs/SYNTAX.md, "Clauses"): its
// concrete syntax tree, nothing of it resolved. The empty text has no
// conjunct.
func ParseSyntax(text string) (Syntax, error) {
	s, err := parseSyntax(text)
	if err != nil {
		return Syntax{}, fmt.Errorf("clause.ParseSyntax: %q: %w", text, err)
	}
	return s, nil
}

// ParseStep2 reads a clause in the grammar of step 2 of
// docs/NO_BUILTIN_SYNTAX.md, which writes the constructs as the tools' own
// @ builtins and @exists and escapes @ by \@: what csdflint -rewrite reads,
// and what a test writes a construct in.
func ParseStep2(text string) (And, error) {
	s, err := parseSyntaxIn(text, true)
	if err != nil {
		return And{}, fmt.Errorf("clause.ParseStep2: %q: %w", text, err)
	}
	return formula(s, false)
}

// ParseSyntaxStep2 reads a clause as written in the grammar of step 2
// (ParseStep2): its concrete syntax tree.
func ParseSyntaxStep2(text string) (Syntax, error) {
	s, err := parseSyntaxIn(text, true)
	if err != nil {
		return Syntax{}, fmt.Errorf("clause.ParseSyntaxStep2: %q: %w", text, err)
	}
	return s, nil
}

func parse(text string, authored bool) (And, error) {
	s, err := parseSyntax(text)
	if err != nil {
		return And{}, err
	}
	return formula(s, authored)
}

func parseSyntax(text string) (Syntax, error) {
	return parseSyntaxIn(text, false)
}

// parseSyntaxIn reads text in the grammar of step 2 when step2.
func parseSyntaxIn(text string, step2 bool) (Syntax, error) {
	p := &parser{src: []rune(text), step2: step2}
	s, err := p.clause()
	if err != nil {
		return Syntax{}, err
	}
	if !p.atEnd() {
		return Syntax{}, fmt.Errorf("unexpected %q at %d", string(p.src[p.pos:]), p.pos)
	}
	return s, nil
}

type parser struct {
	src   []rune
	pos   int
	body  int  // how many ∃ bodies the parser is in
	step2 bool // whether it reads the grammar of step 2 (ParseStep2)
}

func (p *parser) atEnd() bool { return p.pos >= len(p.src) }

func (p *parser) peek() rune { return p.peekAt(0) }

func (p *parser) peekAt(n int) rune {
	if p.pos+n >= len(p.src) {
		return 0
	}
	return p.src[p.pos+n]
}

func (p *parser) hasPrefix(s string) bool {
	return strings.HasPrefix(string(p.src[p.pos:]), s)
}

func (p *parser) expect(s string) error {
	if !p.hasPrefix(s) {
		return fmt.Errorf("expected %q at %d", s, p.pos)
	}
	p.pos += len([]rune(s))
	return nil
}

// clause reads conjuncts up to the end, or, in an ∃ body, up to the ")"
// that closes it.
func (p *parser) clause() (Syntax, error) {
	if p.atEnd() || p.closesBody() {
		return Syntax{}, nil
	}
	var cs []SynConjunct
	for {
		c, err := p.conjunct()
		if err != nil {
			return Syntax{}, err
		}
		cs = append(cs, c)
		if !p.hasPrefix(conjSep) || !p.step2 {
			return Syntax{Conjuncts: cs}, nil
		}
		p.pos += len([]rune(conjSep))
	}
}

func (p *parser) conjunct() (SynConjunct, error) {
	if !p.step2 {
		if word, ok := p.toolConstruct(); ok {
			return nil, fmt.Errorf("the construct @%s at %d is the tools' own syntax, which is no longer read: csdflint -rewrite writes it as a glue's marker (docs/NO_BUILTIN_SYNTAX.md)", word, p.pos)
		}
		return p.atom()
	}
	if p.hasPrefix(existsWord) {
		return p.exists()
	}
	if p.peek() == toolPrefix {
		return p.builtin()
	}
	return p.atom()
}

// toolConstruct is the tool word of the construct of the grammar of step 2
// starting here, a known tool word after @ and followed by (, ok false
// when none does.
func (p *parser) toolConstruct() (string, bool) {
	if p.peek() != toolPrefix {
		return "", false
	}
	word := toolWordAt(p.src[p.pos+1:])
	return word, word != ""
}

// toolWordAt is the known tool word rs starts with, followed by (; "" when
// rs starts with none.
func toolWordAt(rs []rune) string {
	n := 0
	for n < len(rs) && (unicode.IsLetter(rs[n]) || unicode.IsDigit(rs[n]) || rs[n] == '_') {
		n++
	}
	if n == len(rs) || rs[n] != '(' {
		return ""
	}
	word := string(rs[:n])
	if _, ok := Op(word).Spec(); !ok && "@"+word+"(" != existsWord {
		return ""
	}
	return word
}

// escapes is the characters a backslash makes text in the grammar p reads.
func (p *parser) escapes() string {
	if p.step2 {
		return escapableStep2
	}
	return escapable
}

const (
	existsWord = "@exists("
	existsType = " : "
)

// exists reads @exists(name : type) (clause).
func (p *parser) exists() (SynConjunct, error) {
	start := p.pos
	p.pos += len([]rune(existsWord))
	name := p.name()
	if name == "" {
		return nil, fmt.Errorf("@exists at %d: expected a name", start)
	}
	if err := ident.CheckName(name); err != nil {
		return nil, fmt.Errorf("@exists at %d: %w", start, err)
	}
	if err := p.expect(existsType); err != nil {
		return nil, fmt.Errorf("@exists at %d: %w", start, err)
	}
	typ, err := p.existsType()
	if err != nil {
		return nil, fmt.Errorf("@exists at %d: the type %s ranges over: %w", start, name, err)
	}
	if err := p.expect(") ("); err != nil {
		return nil, fmt.Errorf("@exists at %d: %w", start, err)
	}
	p.body++
	body, err := p.clause()
	p.body--
	if err != nil {
		return nil, err
	}
	if len(body.Conjuncts) == 0 {
		return nil, fmt.Errorf("@exists at %d: an empty body", start)
	}
	if err := p.expect(")"); err != nil {
		return nil, fmt.Errorf("@exists at %d: %w", start, err)
	}
	if !p.atEnd() && !p.hasPrefix(conjSep) && !p.closesBody() {
		return nil, fmt.Errorf("@exists at %d: expected %q or the end at %d", start, conjSep, p.pos)
	}
	return &SynExists{Name: name, Type: typ, Body: body, Pos: start}, nil
}

// existsType reads the type of an ∃, up to the ) that closes the binder,
// as written.
func (p *parser) existsType() (string, error) {
	start, depth := p.pos, 0
	for ; p.pos < len(p.src); p.pos++ {
		switch p.src[p.pos] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth < 0 {
			break
		}
	}
	written := string(p.src[start:p.pos])
	if _, err := types.Parse(written); err != nil {
		return "", err
	}
	return written, nil
}

// closesBody reports whether the parser is at the ")" that closes the ∃
// body it is in.
func (p *parser) closesBody() bool { return p.body > 0 && p.peek() == ')' }

// builtin reads @word(term, …), by the table of builtins.
func (p *parser) builtin() (SynConjunct, error) {
	start := p.pos
	p.pos++ // @
	op := Op(p.name())
	spec, ok := op.Spec()
	if !ok {
		return nil, fmt.Errorf("unknown tool word @%s at %d", op, start)
	}
	if err := p.expect("("); err != nil {
		return nil, err
	}
	b := &SynBuiltin{Op: op, Args: []SynTerm{}, Pos: start}
	if op == OpInputs {
		if err := p.inputs(b); err != nil {
			return nil, fmt.Errorf("@%s at %d: %w", op, start, err)
		}
		return b, p.builtinEnd(op, start)
	}
	for i := 0; i < spec.Terms || (spec.Variadic && !p.hasPrefix(")")); i++ {
		if i > 0 {
			if err := p.expect(", "); err != nil {
				return nil, fmt.Errorf("@%s at %d takes %d terms: %w", op, start, spec.Terms, err)
			}
		}
		t, err := p.term()
		if err != nil {
			return nil, fmt.Errorf("@%s at %d: %w", op, start, err)
		}
		b.Args = append(b.Args, t)
	}
	if spec.State {
		if err := p.expect(", "); err != nil {
			return nil, fmt.Errorf("@%s at %d takes a state: %w", op, start, err)
		}
		for {
			s := p.name()
			if s == "" {
				return nil, fmt.Errorf("@%s at %d: expected a state at %d", op, start, p.pos)
			}
			if err := ident.CheckName(s); err != nil {
				return nil, fmt.Errorf("@%s at %d: the state: %w", op, start, err)
			}
			b.States = append(b.States, s)
			if p.expect(", ") != nil {
				break
			}
		}
		if err := CheckStates(b.States); err != nil {
			return nil, fmt.Errorf("@%s at %d: %w", op, start, err)
		}
	}
	return b, p.builtinEnd(op, start)
}

// builtinEnd reads the ")" closing the builtin op at start, which ends its
// conjunct.
func (p *parser) builtinEnd(op Op, start int) error {
	if err := p.expect(")"); err != nil {
		return fmt.Errorf("@%s at %d: %w", op, start, err)
	}
	if !p.atEnd() && !p.hasPrefix(conjSep) && !p.closesBody() {
		return fmt.Errorf("@%s at %d: expected %q or the end at %d", op, start, conjSep, p.pos)
	}
	return nil
}

// inputs reads the body of @inputs, "F | a, … | f, …", into b: the
// function, its inputs, none or more, and the fields it gives, one or more.
func (p *parser) inputs(b *SynBuiltin) error {
	at := p.pos
	b.Function = p.name()
	if b.Function == "" {
		return fmt.Errorf("expected a function at %d", at)
	}
	if err := ident.CheckName(b.Function); err != nil {
		return fmt.Errorf("the function: %w", err)
	}
	if err := p.expect(inputsSep); err != nil {
		return err
	}
	if !p.hasPrefix(inputsSep) {
		if err := p.expect(" "); err != nil {
			return err
		}
		if err := p.terms(b); err != nil {
			return err
		}
	}
	b.Inputs = len(b.Args)
	if err := p.expect(inputsSep + " "); err != nil {
		return err
	}
	return p.terms(b)
}

// terms reads one or more terms separated by ", " into b's terms.
func (p *parser) terms(b *SynBuiltin) error {
	for {
		t, err := p.term()
		if err != nil {
			return err
		}
		b.Args = append(b.Args, t)
		if p.expect(", ") != nil {
			return nil
		}
	}
}

// atom reads text and holes up to an unescaped " ∧ ", the end, or, in an ∃
// body, a ")" that closes more than the atom opened.
func (p *parser) atom() (SynConjunct, error) {
	start := p.pos
	var parts []SynPart
	var text []rune
	depth := 0
	for !p.atEnd() && !(p.step2 && p.hasPrefix(conjSep)) && !(depth == 0 && p.closesBody()) {
		r := p.peek()
		if p.body > 0 && r == '(' {
			depth++
		} else if p.body > 0 && r == ')' {
			depth--
		}
		switch {
		case r == escape && p.peekAt(1) != 0 && strings.ContainsRune(p.escapes(), p.peekAt(1)):
			text = append(text, p.peekAt(1))
			p.pos += 2
		case p.atHole():
			if len(text) > 0 {
				parts, text = append(parts, &SynText{Text: string(text)}), nil
			}
			h, err := p.hole()
			if err != nil {
				return nil, err
			}
			parts = append(parts, h)
		default:
			text = append(text, r)
			p.pos++
		}
	}
	if len(text) > 0 {
		parts = append(parts, &SynText{Text: string(text)})
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty conjunct at %d", p.pos)
	}
	return &SynAtom{Parts: parts, Pos: start}, nil
}

// atHole reports whether a hole starts here: $ before a brace, or before
// what may start a name.
func (p *parser) atHole() bool {
	return p.peek() == holeSigil && (p.peekAt(1) == '{' || startsHoleName(p.peekAt(1)))
}

func (p *parser) hole() (*SynHole, error) {
	start := p.pos
	if p.peekAt(1) == '{' {
		t, err := p.termHole()
		if err != nil {
			return nil, err
		}
		return &SynHole{Term: t, Braced: true, Pos: start}, nil
	}
	t, err := p.nameHole()
	if err != nil {
		return nil, err
	}
	return &SynHole{Term: t, Pos: start}, nil
}

// nameHole reads $name or $name', and the space after it that belongs to
// it.
func (p *parser) nameHole() (SynTerm, error) {
	p.pos++ // $
	start := p.pos
	name := p.name()
	if err := ident.CheckName(name); err != nil {
		return nil, err
	}
	primed := p.prime()
	p.spaceAfterHole()
	return &SynVar{Name: name, Primed: primed, Pos: start}, nil
}

// startsHoleName reports whether r may start the name of a $name hole: an
// identifier character that is not a digit, so that $100 stays text.
func startsHoleName(r rune) bool { return ident.IsRune(r) && !unicode.IsDigit(r) }

// termHole reads ${term}, and the space after it that belongs to it.
func (p *parser) termHole() (SynTerm, error) {
	if !p.step2 {
		return nil, fmt.Errorf("the term hole ${…} at %d is the tools' own syntax, which is no longer read: csdflint -rewrite writes it as the glue's index, field or let, an environment function as the language's call (docs/NO_BUILTIN_SYNTAX.md)", p.pos)
	}
	p.pos += 2 // ${
	t, err := p.term()
	if err != nil {
		return nil, err
	}
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	p.spaceAfterHole()
	return t, nil
}

// spaceAfterHole takes in the one space after a hole that belongs to it:
// one before a character that could continue a name, or before another
// space, so that text after a hole may start with a space before either.
func (p *parser) spaceAfterHole() {
	if p.peek() == ' ' && (ident.IsRune(p.peekAt(1)) || p.peekAt(1) == ' ') {
		p.pos++
	}
}

// term reads a literal, a variable with its path, or an environment
// function applied to its arguments:
//
//	term = literal / id ["'"] *("[" term "]" / "." id) ["'"] / id "(" [term *(", " term)] ")"
//
// A prime after the path primes the variable the path starts from:
// m[k].f' is the entry of m after the step, its key read before it.
func (p *parser) term() (SynTerm, error) {
	start := p.pos
	if p.atLiteral() {
		return p.literal()
	}
	name := p.name()
	if name == "" {
		return nil, fmt.Errorf("expected a term at %d", p.pos)
	}
	if err := ident.CheckName(name); err != nil {
		return nil, fmt.Errorf("at %d: %w", start, err)
	}
	if p.hasPrefix("(") {
		return p.app(name, start)
	}
	primed := p.prime()
	var t SynTerm = &SynVar{Name: name, Primed: primed, Pos: start}
	path := false
	for {
		if p.hasPrefix("[") {
			p.pos++
			k, err := p.term()
			if err != nil {
				return nil, err
			}
			if err := p.expect("]"); err != nil {
				return nil, err
			}
			t, path = &SynIndex{Map: t, Key: k, Pos: start}, true
		} else if p.hasPrefix(".") {
			p.pos++
			f := p.name()
			if f == "" {
				return nil, fmt.Errorf("expected a field at %d", p.pos)
			}
			if err := ident.CheckName(f); err != nil {
				return nil, fmt.Errorf("at %d: %w", p.pos-len([]rune(f)), err)
			}
			t, path = &SynField{Of: t, Name: f, Pos: start}, true
		} else {
			break
		}
	}
	if p.prime() {
		if primed || !path {
			return nil, fmt.Errorf("the term at %d is primed twice", start)
		}
		return &SynPrime{Of: t, Pos: start}, nil
	}
	return t, nil
}

// atLiteral reports whether a literal starts here: a word a term reads as
// one, or what starts no name.
func (p *parser) atLiteral() bool {
	if startsLiteral(p.peek()) {
		return true
	}
	save := p.pos
	w := p.name()
	p.pos = save
	return ident.IsReserved(w) && !strings.HasPrefix(string(p.src[p.pos+len([]rune(w)):]), "(")
}

// literal reads a literal, which is a whole term: nothing is read of it
// and it has no value after the step.
func (p *parser) literal() (SynTerm, error) {
	start := p.pos
	text, pos, err := readLiteral(p.src, p.pos)
	if err != nil {
		return nil, err
	}
	p.pos = pos
	switch p.peek() {
	case '\'':
		return nil, fmt.Errorf("a literal at %d has no value after the step", start)
	case '[', '.':
		return nil, fmt.Errorf("a path starts from a variable, not from the literal %s at %d", text, start)
	}
	return &SynLit{Text: text, Pos: start}, nil
}

func (p *parser) app(fn string, start int) (SynTerm, error) {
	p.pos++ // (
	args := []SynTerm{}
	for !p.hasPrefix(")") {
		if len(args) > 0 {
			if err := p.expect(", "); err != nil {
				return nil, err
			}
		}
		a, err := p.term()
		if err != nil {
			return nil, err
		}
		args = append(args, a)
	}
	p.pos++
	if p.peek() == '\'' {
		return nil, fmt.Errorf("an environment function at %d has no value after the step", p.pos)
	}
	return &SynApp{Fn: fn, Args: args, Pos: start}, nil
}

func (p *parser) prime() bool {
	if p.peek() == '\'' {
		p.pos++
		return true
	}
	return false
}

// name reads an identifier, or nothing.
func (p *parser) name() string {
	start := p.pos
	for !p.atEnd() && ident.IsRune(p.peek()) {
		p.pos++
	}
	return string(p.src[start:p.pos])
}
