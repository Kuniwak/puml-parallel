package provermarkers

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

type tokenKind int

const (
	tHole tokenKind = iota
	tString
	tID
	tNum
	tPunct
	tOp
)

// token is a token of an atom's text: start and end are where it stands
// in the items of the text, value its text, or hole the index of a hole.
type token struct {
	kind       tokenKind
	value      string
	hole       int
	start, end int
}

// valueIs is whether the token's value is s, whatever its kind.
func (t token) valueIs(s string) bool { return t.kind != tHole && t.value == s }

func (t token) punct(s string) bool { return t.kind == tPunct && strings.Contains(s, t.value) }

func (t token) reserved() bool { return t.kind == tID && strings.HasPrefix(t.value, Prefix) }

// Lift is the FORM atom spells: a marker, or a conjunction of markers and
// other atoms; ok is false for an opaque atom. Every version it reads is
// spelled alike. A csdf_ constant of no construct, or applied to arguments
// not of its construct's shape, is a *MarkerError.
func (g *Glue) Lift(atom clause.AtomWire, _ core.Role, _ string) (rendering.Form, bool, error) {
	if len(atom.Text) != len(atom.Holes)+1 {
		return nil, false, fmt.Errorf("provermarkers.Lift: an atom has one piece of text more than it has holes, not %d pieces for %d holes", len(atom.Text), len(atom.Holes))
	}
	for _, h := range atom.Holes {
		if h < 0 {
			return nil, false, fmt.Errorf("provermarkers.Lift: %d is not the index of an argument", h)
		}
	}
	seq := items(atom.Text, atom.Holes)
	primed := slices.Clone(atom.Primed)
	if primed == nil {
		primed = []bool{}
	}
	var joined strings.Builder
	for _, x := range seq {
		if !x.isHole {
			joined.WriteString(x.ch)
		}
	}
	if !strings.Contains(joined.String(), Prefix) {
		return g.conjunctionOfAtoms(seq, primed)
	}
	wrap := func(err error) error {
		var m *MarkerError
		if errors.As(err, &m) {
			return markerError("the atom %q %s", shown(seq), m.Msg)
		}
		return err
	}
	tokens, err := g.scan(seq)
	if err != nil {
		return nil, false, wrap(err)
	}
	var reserved []token
	for _, t := range tokens {
		if t.reserved() {
			reserved = append(reserved, t)
		}
	}
	if len(reserved) == 0 {
		return nil, false, nil
	}
	for _, t := range reserved {
		if _, ok := markers.BySpelling(g.constructs, t.value); !ok {
			spellings := make([]string, len(g.constructs))
			for i, c := range g.constructs {
				spellings[i] = c.Spelling
			}
			sort.Strings(spellings)
			return nil, false, markerError("the atom %q applies %s, which is no constant of the %s markers: the constants are %s",
				shown(seq), t.value, g.prover, strings.Join(spellings, ", "))
		}
	}
	form, err := g.liftTokens(seq, tokens, primed)
	if err != nil {
		return nil, false, wrap(err)
	}
	return form, form != nil, nil
}

func (g *Glue) liftTokens(seq []item, tokens []token, primed []bool) (rendering.Form, error) {
	if err := checkBalanced(tokens); err != nil {
		return nil, err
	}
	l := &lifter{g: g, seq: seq, t: tokens, primed: primed}
	// Every application of a reserved constant has the shape of its
	// construct, wherever it stands; where it stands only decides whether
	// it is lifted.
	for k, t := range tokens {
		if t.reserved() {
			end, err := l.applicationEnd(k)
			if err != nil {
				return nil, err
			}
			if _, err := l.construct(k, end); err != nil {
				return nil, err
			}
		}
	}
	top := topLevel(tokens)
	if g.looserAtTop(top) {
		return nil, nil
	}
	if g.conjoins(top) {
		return l.expr(0, len(tokens))
	}
	if !l.startsMarker(0) {
		return nil, nil
	}
	end, err := l.applicationEnd(0)
	if err != nil {
		return nil, err
	}
	if end != len(tokens) {
		return nil, nil
	}
	return l.construct(0, len(tokens))
}

func (g *Glue) looserAtTop(top []token) bool {
	return slices.ContainsFunc(top, func(t token) bool { return (t.kind == tID || t.kind == tOp) && g.s.looser[t.value] })
}

func (g *Glue) conjoins(top []token) bool {
	return slices.ContainsFunc(top, func(t token) bool { return t.kind == tOp && t.value == g.s.conjunction })
}

// conjunctionOfAtoms is the conjunction of atoms seq, holding no marker,
// spells at its top; ok is false when it is none or the markers cannot
// read it.
func (g *Glue) conjunctionOfAtoms(seq []item, primed []bool) (rendering.Form, bool, error) {
	tokens, err := g.scan(seq)
	if err == nil {
		err = checkBalanced(tokens)
	}
	if err != nil {
		return nil, false, nil
	}
	top := topLevel(tokens)
	if !g.conjoins(top) || g.looserAtTop(top) {
		return nil, false, nil
	}
	form, err := (&lifter{g: g, seq: seq, t: tokens, primed: primed}).expr(0, len(tokens))
	if err != nil {
		return nil, false, nil
	}
	return form, true, nil
}

func text(seq []item, a, b int) string {
	var s strings.Builder
	for k := a; k < b && k < len(seq); k++ {
		s.WriteString(seq[k].ch)
	}
	return s.String()
}

func isSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsSpace(r)
}

func isAlnum(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

var hexPair = regexp.MustCompile(`^[0-9a-f]{2}$`)

func (g *Glue) scan(seq []item) ([]token, error) {
	var tokens []token
	i, n := 0, len(seq)
	isStr := func(j int) bool { return !seq[j].isHole }
	for i < n {
		x := seq[i]
		if x.isHole {
			tokens = append(tokens, token{kind: tHole, hole: x.hole, start: i, end: i + 1})
			i++
			continue
		}
		r, _ := utf8.DecodeRuneInString(x.ch)
		switch {
		case unicode.IsSpace(r):
			i++
		case strings.Contains("()[],", x.ch):
			tokens = append(tokens, token{kind: tPunct, value: x.ch, start: i, end: i + 1})
			i++
		case g.prover == "isabelle" && x.ch == "'" && isText(seq, i+1, "'"):
			j := i + 2
			for j < n && !(seq[j].is("'") && isText(seq, j+1, "'")) {
				if seq[j].isHole {
					return nil, markerError("holds a hole in a string")
				}
				j++
			}
			if j >= n {
				return nil, markerError("holds an unclosed string")
			}
			s := text(seq, i+2, j)
			if !isabelleQuotable(s) {
				return nil, markerError("holds the string %q in quotes, which the markers write as the list of its bytes, [CHR 0x.., ...]: only printable ASCII but quotes and backslashes is written in quotes", s)
			}
			tokens = append(tokens, token{kind: tString, value: s, start: i, end: j + 2})
			i = j + 2
		case g.prover == "lean" && x.ch == `"`:
			j := i + 1
			var chs strings.Builder
			for j < n && !seq[j].is(`"`) {
				if seq[j].isHole {
					return nil, markerError("holds a hole in a string")
				}
				if seq[j].ch == `\` {
					if isText(seq, j+1, `"`) || isText(seq, j+1, `\`) {
						chs.WriteString(seq[j+1].ch)
						j += 2
						continue
					}
					var hexa strings.Builder
					for k := j + 2; k < j+4 && k < n; k++ {
						if isStr(k) {
							hexa.WriteString(seq[k].ch)
						}
					}
					if isText(seq, j+1, "x") && hexPair.MatchString(hexa.String()) {
						v, _ := strconv.ParseUint(hexa.String(), 16, 8)
						if escaped(rune(v)) {
							chs.WriteRune(rune(v))
							j += 4
							continue
						}
					}
					return nil, markerError(`holds an escape the markers do not write: a string escapes only \", \\ and a control character as \xhh`)
				}
				c, _ := utf8.DecodeRuneInString(seq[j].ch)
				if escaped(c) {
					return nil, markerError("holds a control character unescaped in a string")
				}
				chs.WriteString(seq[j].ch)
				j++
			}
			if j >= n {
				return nil, markerError("holds an unclosed string")
			}
			tokens = append(tokens, token{kind: tString, value: chs.String(), start: i, end: j + 1})
			i = j + 1
		case x.ch == `\` && isText(seq, i+1, "<"):
			j := i + 2
			for j < n && isStr(j) && seq[j].ch != ">" {
				j++
			}
			if j < n && seq[j].isHole {
				return nil, markerError("holds a hole in a symbol")
			}
			tokens = append(tokens, token{kind: tOp, value: text(seq, i, j+1), start: i, end: min(j+1, n)})
			i = j + 1
		case unicode.IsLetter(r) || x.ch == "_":
			j := i + 1
			for j < n && isStr(j) && (isAlnum(seq[j].ch) || strings.Contains("_'.", seq[j].ch)) {
				j++
			}
			tokens = append(tokens, token{kind: tID, value: text(seq, i, j), start: i, end: j})
			i = j
		case unicode.IsDigit(r):
			j := i + 1
			for j < n && isStr(j) && isAlnum(seq[j].ch) {
				j++
			}
			tokens = append(tokens, token{kind: tNum, value: text(seq, i, j), start: i, end: j})
			i = j
		case strings.Contains(operatorChars, x.ch):
			j := i + 1
			for j < n && isStr(j) && strings.Contains(operatorChars, seq[j].ch) {
				j++
			}
			tokens = append(tokens, token{kind: tOp, value: text(seq, i, j), start: i, end: j})
			i = j
		default:
			tokens = append(tokens, token{kind: tOp, value: x.ch, start: i, end: i + 1})
			i++
		}
	}
	return tokens, nil
}

func topLevel(tokens []token) []token {
	var out []token
	depth := 0
	for _, t := range tokens {
		switch {
		case t.punct("(["):
			depth++
		case t.punct(")]"):
			depth--
		case depth == 0:
			out = append(out, t)
		}
	}
	return out
}

func checkBalanced(tokens []token) error {
	var stack []string
	for _, t := range tokens {
		switch {
		case t.punct("(["):
			stack = append(stack, t.value)
		case t.punct(")]"):
			if len(stack) == 0 || map[string]string{"(": ")", "[": "]"}[stack[len(stack)-1]] != t.value {
				return markerError("holds an unbalanced bracket")
			}
			stack = stack[:len(stack)-1]
		}
	}
	if len(stack) > 0 {
		return markerError("holds an unclosed bracket")
	}
	return nil
}

type lifter struct {
	g      *Glue
	seq    []item
	t      []token
	primed []bool
}

type span struct{ a, b int }

// errShape is an argument not of its shape, which construct says of.
var errShape = markerError("")

func (l *lifter) conjuncts(a, b int) ([]span, error) {
	var out []span
	depth, start := 0, a
	for k := a; k < b; k++ {
		t := l.t[k]
		switch {
		case t.punct("(["):
			depth++
		case t.punct(")]"):
			depth--
		case depth == 0 && t.kind == tOp && t.value == l.g.s.conjunction:
			out = append(out, span{start, k})
			start = k + 1
		}
	}
	out = append(out, span{start, b})
	if slices.ContainsFunc(out, func(s span) bool { return s.a == s.b }) {
		return nil, markerError("holds a conjunction of an empty operand")
	}
	return out, nil
}

func (l *lifter) startsMarker(a int) bool { return l.t[a].reserved() }

// applicationEnd is the end of the application of the constant at k: its
// arguments run to a closing bracket, a comma or an operator.
func (l *lifter) applicationEnd(k int) (int, error) {
	j := k + 1
	for j < len(l.t) {
		t := l.t[j]
		switch {
		case t.punct("(["):
			c, err := l.closing(j)
			if err != nil {
				return 0, err
			}
			j = c + 1
		case t.kind == tPunct || t.kind == tOp:
			return j, nil
		default:
			j++
		}
	}
	return j, nil
}

func (l *lifter) expr(a, b int) (rendering.Form, error) {
	operands, err := l.conjuncts(a, b)
	if err != nil {
		return nil, err
	}
	if len(operands) == 1 {
		return l.operand(a, b)
	}
	out := []any{}
	for _, s := range operands {
		f, err := l.operand(s.a, s.b)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return rendering.Form{"and": out}, nil
}

func (l *lifter) operand(a, b int) (rendering.Form, error) {
	if l.startsMarker(a) {
		c, _ := markers.BySpelling(l.g.constructs, l.t[a].value)
		if c.Term {
			return nil, markerError("applies %s where a conjunct stands: want %s, a TERM, where a TERM stands", l.t[a].value, l.signature(c))
		}
		return l.construct(a, b)
	}
	enclosed, err := l.enclosed(a, b)
	if err != nil {
		return nil, err
	}
	if enclosed {
		inner, err := l.conjuncts(a+1, b-1)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(inner, func(s span) bool { return l.startsMarker(s.a) }) {
			return l.expr(a+1, b-1)
		}
		return rendering.Form{"atom": l.atom(a+1, b-1)}, nil
	}
	return rendering.Form{"atom": l.atom(a, b)}, nil
}

// enclosed is whether the parenthesis at a closes at b - 1.
func (l *lifter) enclosed(a, b int) (bool, error) {
	if !(l.t[a].kind == tPunct && l.t[a].value == "(" && l.t[b-1].valueIs(")")) {
		return false, nil
	}
	c, err := l.closing(a)
	if err != nil {
		return false, err
	}
	return c == b-1, nil
}

func (l *lifter) closing(a int) (int, error) {
	depth := 0
	for k := a; k < len(l.t); k++ {
		t := l.t[k]
		if t.punct("([") {
			depth++
		} else if t.punct(")]") {
			depth--
			if depth == 0 {
				return k, nil
			}
		}
	}
	return 0, markerError("holds an unclosed bracket")
}

func (l *lifter) atom(a, b int) map[string]any {
	start, end := l.t[a].start, min(l.t[b-1].end, len(l.seq))
	text, holes := unflatten(strip(l.seq[start:end]))
	return map[string]any{"text": text, "holes": holes, "primed": slices.Clone(l.primed)}
}

// groups are the arguments from a to b: each one token or a bracketed
// group.
func (l *lifter) groups(a, b int) ([]span, error) {
	var out []span
	for k := a; k < b; {
		t := l.t[k]
		var end int
		switch {
		case t.punct("(["):
			c, err := l.closing(k)
			if err != nil {
				return nil, err
			}
			end = c + 1
		case t.kind == tPunct:
			return nil, markerError("holds %q where an argument is wanted", t.value)
		default:
			end = k + 1
		}
		out = append(out, span{k, end})
		k = end
	}
	return out, nil
}

func (l *lifter) construct(a, b int) (rendering.Form, error) {
	name := l.t[a].value
	c, _ := markers.BySpelling(l.g.constructs, name)
	args, err := l.groups(a+1, b)
	if err != nil {
		return nil, err
	}
	want := len(c.Shapes)
	if c.Rest != "" {
		want++
	}
	if len(args) != want {
		return nil, markerError("applies %s to %d arguments, but it takes %d: want %s", name, len(args), want, l.signature(c))
	}
	flat, err := l.arguments(c, args)
	if err != nil {
		var m *MarkerError
		if errors.As(err, &m) {
			return nil, markerError("applies %s to arguments of another shape: want %s", name, l.signature(c))
		}
		return nil, err
	}
	if _, ok := c.FlatShapes(len(flat)); !ok {
		return nil, markerError("applies %s to arguments of another shape: want %s", name, l.signature(c))
	}
	if fixed, ok := c.BindingsAt(); ok {
		seen := map[int]bool{}
		for i := fixed; i < len(flat); i += 2 {
			seen[flat[i].(int)] = true
		}
		if 2*len(seen) != len(flat)-fixed {
			return nil, markerError("applies %s binding a hole twice: want %s, each hole bound once", name, l.signature(c))
		}
		flat = markers.Bindings(flat, fixed, l.primed)
	}
	return markers.Form(c, flat), nil
}

// arguments are the arguments args of c lifted, in the order of its
// shapes, the rest each one argument and the BINDINGS a HOLE and a TERM
// for each binding (markers.FlatBindings).
func (l *lifter) arguments(c markers.Construct, args []span) ([]any, error) {
	var values []any
	for i, s := range c.Shapes {
		if s == markers.ShapeBindings {
			bs, err := l.bindings(args[i].a, args[i].b)
			if err != nil {
				return nil, err
			}
			values = append(values, bs...)
			continue
		}
		v, err := l.arg(s, args[i].a, args[i].b)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	if c.Rest != "" {
		last := args[len(args)-1]
		items, err := l.items(last.a, last.b, "[")
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			v, err := l.arg(c.Rest, it.a, it.b)
			if err != nil {
				return nil, err
			}
			values = append(values, v)
		}
	}
	return values, nil
}

func (l *lifter) signature(c markers.Construct) string {
	words := []string{c.Spelling}
	for _, s := range c.Shapes {
		words = append(words, strings.ToUpper(string(s)))
	}
	if c.Rest != "" {
		words = append(words, "["+strings.ToUpper(string(c.Rest))+", ...]")
	}
	return strings.Join(words, " ")
}

// items are the items of the list from a to b, opened by opening, split
// at its top-level commas.
func (l *lifter) items(a, b int, opening string) ([]span, error) {
	if !(l.t[a].valueIs(opening) && l.t[a].kind == tPunct) {
		return nil, errShape
	}
	c, err := l.closing(a)
	if err != nil {
		return nil, err
	}
	if c != b-1 {
		return nil, errShape
	}
	var out []span
	depth, start := 0, a+1
	for k := a + 1; k < b-1; k++ {
		t := l.t[k]
		switch {
		case t.punct("(["):
			depth++
		case t.punct(")]"):
			depth--
		case depth == 0 && t.kind == tPunct && t.value == ",":
			out = append(out, span{start, k})
			start = k + 1
		}
	}
	if start < b-1 || len(out) > 0 {
		out = append(out, span{start, b - 1})
	}
	if slices.ContainsFunc(out, func(s span) bool { return s.a == s.b }) {
		return nil, errShape
	}
	return out, nil
}

func (l *lifter) hole(a, b int) (int, error) {
	if b-a != 1 || l.t[a].kind != tHole {
		return 0, errShape
	}
	return l.t[a].hole, nil
}

// pair is the two items of the tuple from a to b.
func (l *lifter) pair(a, b int) ([]span, error) {
	enclosed, err := l.enclosed(a, b)
	if err != nil {
		return nil, err
	}
	if !enclosed {
		return nil, errShape
	}
	inner, err := l.items(a, b, "(")
	if err != nil {
		return nil, err
	}
	if len(inner) != 2 {
		return nil, errShape
	}
	return inner, nil
}

// bindings are the bindings of the list from a to b, a HOLE and a TERM
// for each.
func (l *lifter) bindings(a, b int) ([]any, error) {
	items, err := l.items(a, b, "[")
	if err != nil {
		return nil, err
	}
	var out []any
	for _, it := range items {
		p, err := l.pair(it.a, it.b)
		if err != nil {
			return nil, err
		}
		h, err := l.hole(p[0].a, p[0].b)
		if err != nil {
			return nil, err
		}
		term, err := l.arg(markers.ShapeTerm, p[1].a, p[1].b)
		if err != nil {
			return nil, err
		}
		out = append(out, h, term)
	}
	return out, nil
}

func (l *lifter) arg(shape markers.Shape, a, b int) (any, error) {
	switch shape {
	case markers.ShapeTerm:
		if b-a == 1 && l.t[a].kind == tHole {
			return map[string]any{"arg": l.t[a].hole}, nil
		}
		enclosed, err := l.enclosed(a, b)
		if err != nil {
			return nil, err
		}
		if !enclosed {
			return nil, errShape
		}
		if l.startsMarker(a + 1) {
			if c, _ := markers.BySpelling(l.g.constructs, l.t[a+1].value); c.Term {
				return l.construct(a+1, b-1)
			}
		}
		v, ok, err := (&values{g: l.g, t: l.t[a+1 : b-1]}).read()
		if err != nil {
			return nil, err
		}
		if ok {
			return map[string]any{"value": v}, nil
		}
		return map[string]any{"term": l.atom(a+1, b-1)}, nil
	case markers.ShapeString:
		s, ok, err := (&values{g: l.g, t: l.t[a:b]}).wholeString()
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errShape
		}
		return s, nil
	case markers.ShapeHole:
		return l.hole(a, b)
	case markers.ShapeHoles:
		items, err := l.items(a, b, "[")
		if err != nil {
			return nil, err
		}
		out := []any{}
		for _, it := range items {
			h, err := l.hole(it.a, it.b)
			if err != nil {
				return nil, err
			}
			out = append(out, h)
		}
		return out, nil
	case markers.ShapePairs:
		items, err := l.items(a, b, "[")
		if err != nil {
			return nil, err
		}
		out := []any{}
		for _, it := range items {
			p, err := l.pair(it.a, it.b)
			if err != nil {
				return nil, err
			}
			pair := []any{}
			for _, x := range p {
				h, err := l.hole(x.a, x.b)
				if err != nil {
					return nil, err
				}
				pair = append(pair, h)
			}
			out = append(out, pair)
		}
		return out, nil
	case markers.ShapeForm:
		enclosed, err := l.enclosed(a, b)
		if err != nil {
			return nil, err
		}
		if !enclosed || b-a == 2 {
			return nil, errShape
		}
		return l.expr(a+1, b-1)
	}
	return nil, errShape
}

// values reads a literal from tokens, as Glue.literal writes it, into a
// value of the tagged encoding.
type values struct {
	g *Glue
	t []token
	k int
}

// errNotValue is tokens that are no literal.
var errNotValue = errors.New("no value")

func (v *values) read() (any, bool, error) {
	x, err := v.value()
	if errors.Is(err, errNotValue) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return x, v.k == len(v.t), nil
}

func (v *values) wholeString() (string, bool, error) {
	s, err := v.string()
	if errors.Is(err, errNotValue) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return s, v.k == len(v.t), nil
}

func (v *values) peek() (token, bool) {
	if v.k < len(v.t) {
		return v.t[v.k], true
	}
	return token{}, false
}

// take is the next token, of kind, and of the value value unless any.
func (v *values) take(kind tokenKind, value string, any bool) (token, error) {
	t, ok := v.peek()
	if !ok || t.kind != kind || !any && t.value != value {
		return token{}, errNotValue
	}
	v.k++
	return t, nil
}

func (v *values) value() (any, error) {
	t, err := v.take(tID, "", true)
	if err != nil {
		return nil, err
	}
	val := v.g.s.val
	switch t.value {
	case val + "ValInt":
		n, err := v.integer()
		if err != nil {
			return nil, err
		}
		return json.Number(n.String()), nil
	case val + "ValBool":
		return v.boolean()
	case val + "ValFloat":
		return v.float()
	case val + "ValString":
		return v.string()
	case val + "ValArray":
		items, err := v.sequence(v.value)
		if err != nil {
			return nil, err
		}
		return map[string]any{"tuple": items}, nil
	case val + "ValDict":
		entries, err := v.sequence(v.entry)
		if err != nil {
			return nil, err
		}
		for i := 1; i < len(entries); i++ {
			if entries[i-1].([]any)[0].(string) >= entries[i].([]any)[0].(string) {
				return nil, errNotValue
			}
		}
		return map[string]any{"map": entries}, nil
	}
	return nil, errNotValue
}

func (v *values) entry() (any, error) {
	if _, err := v.take(tPunct, "(", false); err != nil {
		return nil, err
	}
	key, err := v.string()
	if err != nil {
		return nil, err
	}
	if _, err := v.take(tPunct, ",", false); err != nil {
		return nil, err
	}
	x, err := v.value()
	if err != nil {
		return nil, err
	}
	if _, err := v.take(tPunct, ")", false); err != nil {
		return nil, err
	}
	return []any{key, x}, nil
}

// float is the float of the canonical parts the tokens give, written as
// clause.CanonicalFloat writes it.
func (v *values) float() (any, error) {
	neg, err := v.boolean()
	if err != nil {
		return nil, err
	}
	sig, err := v.integer()
	if err != nil {
		return nil, err
	}
	exp, err := v.integer()
	if err != nil {
		return nil, err
	}
	if sig.Sign() < 0 || !(sig.Bit(0) == 1 || sig.Sign() == 0 && exp.Sign() == 0 && !neg) {
		return nil, errNotValue
	}
	f, _ := new(big.Float).SetInt(sig).Float64()
	if !exp.IsInt64() || math.IsInf(f, 0) {
		return nil, fmt.Errorf("the float of ValFloat %s %s is beyond a float of 64 bits", sig, exp)
	}
	f = math.Ldexp(f, int(max(min(exp.Int64(), 1<<20), -(1<<20))))
	if math.IsInf(f, 0) {
		return nil, fmt.Errorf("the float of ValFloat %s %s is beyond a float of 64 bits", sig, exp)
	}
	if neg {
		f = -f
	}
	return json.Number(clause.CanonicalFloat(f)), nil
}

func (v *values) sequence(item func() (any, error)) ([]any, error) {
	if _, err := v.take(tPunct, "[", false); err != nil {
		return nil, err
	}
	out := []any{}
	if t, ok := v.peek(); ok && t.valueIs("]") {
		v.k++
		return out, nil
	}
	for {
		x, err := item()
		if err != nil {
			return nil, err
		}
		out = append(out, x)
		t, err := v.take(tPunct, "", true)
		if err != nil {
			return nil, err
		}
		if t.value == "]" {
			return out, nil
		}
		if t.value != "," {
			return nil, errNotValue
		}
	}
}

// decimal is the integer of the decimal digits s; ok is false for other
// text.
func decimal(s string) (*big.Int, bool) {
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return nil, false
	}
	return new(big.Int).SetString(s, 10)
}

func (v *values) integer() (*big.Int, error) {
	if t, ok := v.peek(); ok && t.kind == tNum {
		if n, ok := decimal(t.value); ok {
			v.k++
			return n, nil
		}
	}
	if _, err := v.take(tPunct, "(", false); err != nil {
		return nil, err
	}
	if _, err := v.take(tOp, "-", false); err != nil {
		return nil, err
	}
	t, err := v.take(tNum, "", true)
	if err != nil {
		return nil, err
	}
	if _, err := v.take(tPunct, ")", false); err != nil {
		return nil, err
	}
	n, ok := decimal(t.value)
	if !ok || n.Sign() == 0 {
		return nil, errNotValue
	}
	return n.Neg(n), nil
}

func (v *values) boolean() (bool, error) {
	t, err := v.take(tID, "", true)
	if err != nil {
		return false, err
	}
	switch t.value {
	case v.g.s.true_:
		return true, nil
	case v.g.s.false_:
		return false, nil
	}
	return false, errNotValue
}

var chrHex = regexp.MustCompile(`^0x[0-9A-F]{2}$`)

func (v *values) string() (string, error) {
	if t, ok := v.peek(); ok && t.kind == tString {
		v.k++
		return t.value, nil
	}
	if v.g.prover != "isabelle" {
		return "", errNotValue
	}
	bytes, err := v.sequence(func() (any, error) {
		if _, err := v.take(tID, "CHR", false); err != nil {
			return nil, err
		}
		t, err := v.take(tNum, "", true)
		if err != nil {
			return nil, err
		}
		if !chrHex.MatchString(t.value) {
			return nil, markerError("holds CHR %s, which the markers write as CHR 0xHH", t.value)
		}
		b, _ := strconv.ParseUint(t.value[2:], 16, 8)
		return byte(b), nil
	})
	if err != nil {
		return "", err
	}
	bs := make([]byte, len(bytes))
	for i, b := range bytes {
		bs[i] = b.(byte)
	}
	if !utf8.Valid(bs) {
		return "", markerError("holds a list of bytes that is no UTF-8")
	}
	s := string(bs)
	if isabelleQuotable(s) {
		return "", markerError("holds the string %q as a list of bytes, which the markers write in quotes", s)
	}
	return s, nil
}

// The markers of a proof glue are a rendering.
var _ rendering.Glue = (*Glue)(nil)
