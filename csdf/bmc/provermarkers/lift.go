package provermarkers

import (
	"errors"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyunicode"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// Lift is the FORM atom spells, a marker or a conjunction of markers and
// other atoms; nil for an opaque atom. A *MarkerError says the atom
// applies a csdf_ constant otherwise than a construct's shape.
func (m *Markers) Lift(atom any) (any, error) {
	s, err := flatten(atom)
	if err != nil {
		return nil, err
	}
	p, err := pyvalue.Item(atom, "primed")
	if err != nil {
		return nil, err
	}
	primed, err := pyvalue.Items(p)
	if err != nil {
		return nil, err
	}
	var joined strings.Builder
	for _, x := range s {
		if !x.isHole {
			joined.WriteRune(x.r)
		}
	}
	if !strings.Contains(joined.String(), prefix) {
		return m.conjunctionOfAtoms(s, primed)
	}
	within := func(err error) error {
		var me *MarkerError
		if errors.As(err, &me) {
			return markerError("the atom %s %s", pyvalue.StrRepr(shown(s)), me.Msg)
		}
		return err
	}
	tokens, err := m.scan(s)
	if err != nil {
		return nil, within(err)
	}
	var reserved []token
	for _, t := range tokens {
		if t.reserved() {
			reserved = append(reserved, t)
		}
	}
	if len(reserved) == 0 {
		return nil, nil
	}
	for _, t := range reserved {
		if _, ok := m.bySpelling[t.val]; !ok {
			return nil, markerError("the atom %s applies %s, which is no constant of the %s markers: the constants are %s", pyvalue.StrRepr(shown(s)), t.val, m.prover, m.constants)
		}
	}
	form, err := m.liftTokens(s, tokens, primed)
	return form, within(err)
}

func (m *Markers) liftTokens(s seq, tokens []token, primed []any) (any, error) {
	if err := checkBalanced(tokens); err != nil {
		return nil, err
	}
	l := &lifter{m: m, seq: s, t: tokens, primed: primed}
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
	if m.anyLooser(top) {
		return nil, nil
	}
	if m.conjoins(top) {
		return l.expr(0, len(tokens))
	}
	end, err := l.applicationEnd(0)
	if err != nil {
		return nil, err
	}
	if !l.startsMarker(0) || end != len(tokens) {
		return nil, nil
	}
	return l.construct(0, len(tokens))
}

func (m *Markers) conjoins(top []token) bool {
	return slices.ContainsFunc(top, func(t token) bool { return t.kind == kindOp && t.val == m.syntax.conjunction })
}

func (m *Markers) anyLooser(top []token) bool {
	return slices.ContainsFunc(top, func(t token) bool {
		return (t.kind == kindID || t.kind == kindOp) && slices.Contains(m.syntax.looser, t.val)
	})
}

// conjunctionOfAtoms is the conjunction of atoms s, holding no marker,
// spells at its top; nil when it is none or the markers cannot read it.
func (m *Markers) conjunctionOfAtoms(s seq, primed []any) (any, error) {
	tokens, err := m.scan(s)
	if err == nil {
		err = checkBalanced(tokens)
	}
	if err != nil {
		return nil, notMarker(err)
	}
	top := topLevel(tokens)
	if !m.conjoins(top) || m.anyLooser(top) {
		return nil, nil
	}
	form, err := (&lifter{m: m, seq: s, t: tokens, primed: primed}).expr(0, len(tokens))
	if err != nil {
		return nil, notMarker(err)
	}
	return form, nil
}

// notMarker is err unless it is a *MarkerError, which it drops.
func notMarker(err error) error {
	var me *MarkerError
	if errors.As(err, &me) {
		return nil
	}
	return err
}

type kind int

const (
	kindHole kind = iota
	kindString
	kindID
	kindNum
	kindPunct
	kindOp
)

// token is a token of an atom: its kind, its text (a string's value), the
// hole it reads, and where it starts and ends in the atom's characters.
type token struct {
	kind        kind
	val         string
	hole        pyvalue.Int
	start, stop int
}

func (t token) reserved() bool   { return t.kind == kindID && strings.HasPrefix(t.val, prefix) }
func (t token) isOpening() bool  { return t.kind == kindPunct && (t.val == "(" || t.val == "[") }
func (t token) isClosing() bool  { return t.kind == kindPunct && (t.val == ")" || t.val == "]") }
func (t token) is(v string) bool { return t.kind == kindPunct && t.val == v }
func isOperator(r rune) bool     { return strings.ContainsRune("-<>|&=~:+*/!^%", r) }
func (s seq) at(i int) (rune, bool) {
	if i < len(s) && !s[i].isHole {
		return s[i].r, true
	}
	return 0, false
}

func (s seq) text(a, b int) string {
	var out strings.Builder
	for _, p := range s[a:b] {
		if !p.isHole {
			out.WriteRune(p.r)
		}
	}
	return out.String()
}

var lowerHex = regexp.MustCompile(`^[0-9a-f]{2}$`)

func (m *Markers) scan(s seq) ([]token, error) {
	var tokens []token
	n := len(s)
	for i := 0; i < n; {
		if s[i].isHole {
			tokens = append(tokens, token{kind: kindHole, hole: s[i].hole, start: i, stop: i + 1})
			i++
			continue
		}
		x := s[i].r
		next, _ := s.at(i + 1)
		switch {
		case pyunicode.IsSpace(x):
			i++
		case strings.ContainsRune("()[],", x):
			tokens = append(tokens, token{kind: kindPunct, val: string(x), start: i, stop: i + 1})
			i++
		case m.prover == target.NameIsabelle && x == '\'' && next == '\'' && !s[i+1].isHole:
			j := i + 2
			for j < n {
				if r, ok := s.at(j); ok && r == '\'' {
					if r2, ok := s.at(j + 1); ok && r2 == '\'' {
						break
					}
				}
				if s[j].isHole {
					return nil, markerError("holds a hole in a string")
				}
				j++
			}
			if j >= n {
				return nil, markerError("holds an unclosed string")
			}
			text := s.text(i+2, j)
			if !isabelleQuotable(text) {
				return nil, markerError("holds the string ''%s'', which the markers write as the list of its bytes, [CHR 0x.., ...]: only printable ASCII but quotes and backslashes is written in quotes", text)
			}
			tokens = append(tokens, token{kind: kindString, val: text, start: i, stop: j + 2})
			i = j + 2
		case m.prover == target.NameLean && x == '"':
			j := i + 1
			var cs strings.Builder
			closed := false
		scanning:
			for j < n {
				if s[j].isHole {
					return nil, markerError("holds a hole in a string")
				}
				switch c := s[j].r; {
				case c == '"':
					closed = true
					break scanning
				case c == '\\':
					esc, _ := s.at(j + 1)
					if j+1 < n && !s[j+1].isHole && (esc == '"' || esc == '\\') {
						cs.WriteRune(esc)
						j += 2
						continue
					}
					hexa := s.text(min(j+2, n), min(j+4, n))
					if j+1 < n && !s[j+1].isHole && esc == 'x' && lowerHex.MatchString(hexa) {
						v, _ := new(big.Int).SetString(hexa, 16)
						if r := rune(v.Int64()); escaped(r) {
							cs.WriteRune(r)
							j += 4
							continue
						}
					}
					return nil, markerError(`holds an escape the markers do not write: a string escapes only \", \\ and a control character as \xhh`)
				case escaped(c):
					return nil, markerError("holds a control character unescaped in a string")
				default:
					cs.WriteRune(c)
					j++
				}
			}
			if !closed {
				return nil, markerError("holds an unclosed string")
			}
			tokens = append(tokens, token{kind: kindString, val: cs.String(), start: i, stop: j + 1})
			i = j + 1
		case x == '\\' && next == '<' && !s[i+1].isHole:
			j := i + 2
			for j < n && !s[j].isHole && s[j].r != '>' {
				j++
			}
			if j < n && s[j].isHole {
				return nil, pyvalue.TypeError("sequence item %d: expected str instance, int found", j-i)
			}
			stop := min(j+1, n)
			tokens = append(tokens, token{kind: kindOp, val: s.text(i, stop), start: i, stop: j + 1})
			i = j + 1
		case pyunicode.IsAlpha(x) || x == '_':
			j := i + 1
			for ; j < n; j++ {
				r, ok := s.at(j)
				if !ok || !(pyunicode.IsAlnum(r) || strings.ContainsRune("_'.", r)) {
					break
				}
			}
			tokens = append(tokens, token{kind: kindID, val: s.text(i, j), start: i, stop: j})
			i = j
		case pyunicode.IsDigit(x):
			j := i + 1
			for ; j < n; j++ {
				r, ok := s.at(j)
				if !ok || !pyunicode.IsAlnum(r) {
					break
				}
			}
			tokens = append(tokens, token{kind: kindNum, val: s.text(i, j), start: i, stop: j})
			i = j
		case isOperator(x):
			j := i + 1
			for ; j < n; j++ {
				r, ok := s.at(j)
				if !ok || !isOperator(r) {
					break
				}
			}
			tokens = append(tokens, token{kind: kindOp, val: s.text(i, j), start: i, stop: j})
			i = j
		default:
			tokens = append(tokens, token{kind: kindOp, val: string(x), start: i, stop: i + 1})
			i++
		}
	}
	return tokens, nil
}

// topLevel is the tokens outside any bracket.
func topLevel(tokens []token) []token {
	var out []token
	depth := 0
	for _, t := range tokens {
		switch {
		case t.isOpening():
			depth++
		case t.isClosing():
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
		if t.isOpening() {
			stack = append(stack, t.val)
		} else if t.isClosing() {
			if len(stack) == 0 || map[string]string{"(": ")", "[": "]"}[stack[len(stack)-1]] != t.val {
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

// strip is s without the spaces at either end.
func strip(s seq) seq {
	a, b := 0, len(s)
	for a < b && !s[a].isHole && pyunicode.IsSpace(s[a].r) {
		a++
	}
	for b > a && !s[b-1].isHole && pyunicode.IsSpace(s[b-1].r) {
		b--
	}
	return s[a:b]
}

type span struct{ a, b int }

// lifter lifts the tokens of an atom.
type lifter struct {
	m      *Markers
	seq    seq
	t      []token
	primed []any
}

// errShape is the marker error a shape's reading gives up with, worded by
// the construct reading it.
var errShape = &MarkerError{}

func (l *lifter) startsMarker(a int) bool { return a < len(l.t) && l.t[a].reserved() }

func (l *lifter) closing(a int) (int, error) {
	depth := 0
	for k := a; k < len(l.t); k++ {
		if l.t[k].isOpening() {
			depth++
		} else if l.t[k].isClosing() {
			depth--
			if depth == 0 {
				return k, nil
			}
		}
	}
	return 0, markerError("holds an unclosed bracket")
}

func (l *lifter) conjuncts(a, b int) ([]span, error) {
	var out []span
	depth, start := 0, a
	for k := a; k < b; k++ {
		t := l.t[k]
		switch {
		case t.isOpening():
			depth++
		case t.isClosing():
			depth--
		case depth == 0 && t.kind == kindOp && t.val == l.m.syntax.conjunction:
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

// applicationEnd is the end of the application of the constant at k: its
// arguments run to a closing bracket, a comma or an operator.
func (l *lifter) applicationEnd(k int) (int, error) {
	j := k + 1
	for j < len(l.t) {
		t := l.t[j]
		if t.isOpening() {
			c, err := l.closing(j)
			if err != nil {
				return 0, err
			}
			j = c + 1
		} else if t.kind == kindPunct || t.kind == kindOp {
			return j, nil
		} else {
			j++
		}
	}
	return j, nil
}

func (l *lifter) expr(a, b int) (any, error) {
	operands, err := l.conjuncts(a, b)
	if err != nil {
		return nil, err
	}
	if len(operands) == 1 {
		return l.operand(a, b)
	}
	out := pyvalue.List{}
	for _, o := range operands {
		f, err := l.operand(o.a, o.b)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return pyvalue.Obj("and", out), nil
}

func (l *lifter) operand(a, b int) (any, error) {
	if l.startsMarker(a) {
		c := l.m.bySpelling[l.t[a].val]
		if c.Term {
			return nil, markerError("applies %s where a conjunct stands: want %s, a TERM, where a TERM stands", l.t[a].val, l.signature(c))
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
		return pyvalue.Obj("atom", l.atom(a+1, b-1)), nil
	}
	return pyvalue.Obj("atom", l.atom(a, b)), nil
}

// enclosed says whether the parenthesis at a closes at b - 1.
func (l *lifter) enclosed(a, b int) (bool, error) {
	if !(l.t[a].is("(") && b >= 1 && l.t[b-1].kind != kindHole && l.t[b-1].val == ")") {
		return false, nil
	}
	c, err := l.closing(a)
	return c == b-1, err
}

func (l *lifter) atom(a, b int) *pyvalue.Object {
	var s seq
	if start, stop := l.t[a].start, l.t[b-1].stop; start <= stop {
		s = l.seq[start:stop]
	}
	text, holes := unflatten(strip(s))
	return pyvalue.Obj("text", text, "holes", holes, "primed", pyvalue.List(slices.Clone(l.primed)))
}

// groups are the arguments from a to b: each one token or a bracketed group.
func (l *lifter) groups(a, b int) ([]span, error) {
	var out []span
	for k := a; k < b; {
		t := l.t[k]
		end := k + 1
		if t.isOpening() {
			c, err := l.closing(k)
			if err != nil {
				return nil, err
			}
			end = c + 1
		} else if t.kind == kindPunct {
			return nil, markerError("holds %s where an argument is wanted", pyvalue.StrRepr(t.val))
		}
		out = append(out, span{k, end})
		k = end
	}
	return out, nil
}

func (l *lifter) construct(a, b int) (any, error) {
	name := l.t[a].val
	c := l.m.bySpelling[name]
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
	values, err := l.values(c, args)
	var me *MarkerError
	if errors.As(err, &me) {
		return nil, markerError("applies %s to arguments of another shape: want %s", name, l.signature(c))
	}
	if err != nil {
		return nil, err
	}
	for k, shape := range c.Shapes {
		if shape != shapeBindings {
			continue
		}
		bindings := values[k].(pyvalue.List)
		var holes []string
		for _, b := range bindings {
			h, _ := b.(*pyvalue.Object).Get("hole")
			if key := h.(pyvalue.Int).N.String(); !slices.Contains(holes, key) {
				holes = append(holes, key)
			}
		}
		if len(holes) != len(bindings) {
			return nil, markerError("applies %s binding a hole twice: want %s, each hole bound once", name, l.signature(c))
		}
	}
	if c.Fields == nil {
		return pyvalue.Obj(c.Name, pyvalue.List(values)), nil
	}
	fields := &pyvalue.Object{}
	for k, f := range c.Fields {
		fields.Set(f, values[k])
	}
	return pyvalue.Obj(c.Name, fields), nil
}

func (l *lifter) values(c constructs.Row, args []span) ([]any, error) {
	var values []any
	for k, shape := range c.Shapes {
		v, err := l.arg(shape, args[k].a, args[k].b)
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
		var rest []any
		for _, it := range items {
			v, err := l.arg(c.Rest, it.a, it.b)
			if err != nil {
				return nil, err
			}
			rest = append(rest, v)
		}
		if len(rest) < c.Least {
			return nil, errShape
		}
		values = append(values, rest...)
	}
	return values, nil
}

func (l *lifter) signature(c constructs.Row) string {
	words := []string{c.Spellings[string(l.m.prover)]}
	for _, s := range c.Shapes {
		words = append(words, strings.ToUpper(s))
	}
	if c.Rest != "" {
		words = append(words, "["+strings.ToUpper(c.Rest)+", ...]")
	}
	return strings.Join(words, " ")
}

// items are the items of the list from a to b, split at its top-level
// commas; a tuple's, given its opening bracket.
func (l *lifter) items(a, b int, opening string) ([]span, error) {
	if !l.t[a].is(opening) {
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
		case t.isOpening():
			depth++
		case t.isClosing():
			depth--
		case depth == 0 && t.is(","):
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

func (l *lifter) itemsOfTuple(a, b int) []span {
	var out []span
	start := a + 1
	for k := a + 1; k < b-1; k++ {
		if l.t[k].is(",") {
			out = append(out, span{start, k})
			start = k + 1
		}
	}
	return append(out, span{start, b - 1})
}

func (l *lifter) hole(a, b int) (pyvalue.Int, error) {
	if b-a != 1 || l.t[a].kind != kindHole {
		return pyvalue.Int{}, errShape
	}
	return l.t[a].hole, nil
}

func (l *lifter) arg(shape string, a, b int) (any, error) {
	switch shape {
	case shapeTerm:
		if b-a == 1 && l.t[a].kind == kindHole {
			return pyvalue.Obj("arg", l.t[a].hole), nil
		}
		enclosed, err := l.enclosed(a, b)
		if err != nil {
			return nil, err
		}
		if !enclosed {
			return nil, errShape
		}
		if l.startsMarker(a+1) && l.m.bySpelling[l.t[a+1].val].Term {
			return l.construct(a+1, b-1)
		}
		v, ok, err := l.m.read(l.t[a+1 : b-1])
		if err != nil {
			return nil, err
		}
		if ok {
			return pyvalue.Obj("value", v), nil
		}
		return pyvalue.Obj("term", l.atom(a+1, b-1)), nil
	case shapeString:
		v := &values{m: l.m, t: l.t[a:b]}
		s, err := v.string()
		if errors.Is(err, errNotValue) || err == nil && v.k != len(v.t) {
			return nil, errShape
		}
		if err != nil {
			return nil, err
		}
		return s, nil
	case shapeHole:
		return l.hole(a, b)
	case shapeHoles:
		items, err := l.items(a, b, "[")
		if err != nil {
			return nil, err
		}
		out := pyvalue.List{}
		for _, it := range items {
			h, err := l.hole(it.a, it.b)
			if err != nil {
				return nil, err
			}
			out = append(out, h)
		}
		return out, nil
	case shapePairs:
		items, err := l.items(a, b, "[")
		if err != nil {
			return nil, err
		}
		pairs := pyvalue.List{}
		for _, it := range items {
			enclosed, err := l.enclosed(it.a, it.b)
			if err != nil {
				return nil, err
			}
			if !enclosed {
				return nil, errShape
			}
			inner := l.itemsOfTuple(it.a, it.b)
			if len(inner) != 2 {
				return nil, errShape
			}
			pair := pyvalue.List{}
			for _, p := range inner {
				h, err := l.hole(p.a, p.b)
				if err != nil {
					return nil, err
				}
				pair = append(pair, h)
			}
			pairs = append(pairs, pair)
		}
		return pairs, nil
	case shapeBindings:
		items, err := l.items(a, b, "[")
		if err != nil {
			return nil, err
		}
		bindings := pyvalue.List{}
		for _, it := range items {
			enclosed, err := l.enclosed(it.a, it.b)
			if err != nil {
				return nil, err
			}
			if !enclosed {
				return nil, errShape
			}
			inner, err := l.items(it.a, it.b, "(")
			if err != nil {
				return nil, err
			}
			if len(inner) != 2 {
				return nil, errShape
			}
			h, err := l.hole(inner[0].a, inner[0].b)
			if err != nil {
				return nil, err
			}
			var primed any = false
			if k, ok := h.Small(); ok && k < len(l.primed) {
				primed = l.primed[k]
			}
			term, err := l.arg(shapeTerm, inner[1].a, inner[1].b)
			if err != nil {
				return nil, err
			}
			bindings = append(bindings, pyvalue.Obj("hole", h, "primed", primed, "term", term))
		}
		if len(bindings) == 0 {
			return nil, errShape
		}
		return bindings, nil
	case shapeForm:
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

// errNotValue is tokens that are no literal.
var errNotValue = errors.New("no literal")

// values reads a literal from tokens, as Render writes it.
type values struct {
	m *Markers
	t []token
	k int
}

// read is the literal of all of tokens; ok is false when they are none.
func (m *Markers) read(tokens []token) (any, bool, error) {
	v := &values{m: m, t: tokens}
	x, err := v.value()
	if errors.Is(err, errNotValue) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return x, v.k == len(tokens), nil
}

func (v *values) peek() (token, bool) {
	if v.k < len(v.t) {
		return v.t[v.k], true
	}
	return token{}, false
}

func (v *values) take(k kind, value ...string) (token, error) {
	t, ok := v.peek()
	if !ok || t.kind != k || len(value) > 0 && t.val != value[0] {
		return token{}, errNotValue
	}
	v.k++
	return t, nil
}

func (v *values) value() (any, error) {
	t, err := v.take(kindID)
	if err != nil {
		return nil, err
	}
	val := v.m.syntax.val
	switch t.val {
	case val + "ValInt":
		n, err := v.integer()
		if err != nil {
			return nil, err
		}
		return pyvalue.Int{N: n}, nil
	case val + "ValBool":
		return v.boolean()
	case val + "ValFloat":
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
		odd := sig.Bit(0) == 1
		if sig.Sign() < 0 || !(odd || sig.Sign() == 0 && exp.Sign() == 0 && !neg) {
			return nil, errNotValue
		}
		f, err := ldexp(sig, exp)
		if err != nil {
			return nil, err
		}
		if neg {
			f = -f
		}
		return f, nil
	case val + "ValString":
		return v.string()
	case val + "ValArray":
		items, err := v.sequence(v.value)
		if err != nil {
			return nil, err
		}
		return pyvalue.Tuple(items), nil
	case val + "ValDict":
		entries, err := v.sequence(func() (any, error) {
			if _, err := v.take(kindPunct, "("); err != nil {
				return nil, err
			}
			key, err := v.string()
			if err != nil {
				return nil, err
			}
			if _, err := v.take(kindPunct, ","); err != nil {
				return nil, err
			}
			x, err := v.value()
			if err != nil {
				return nil, err
			}
			if _, err := v.take(kindPunct, ")"); err != nil {
				return nil, err
			}
			return [2]any{key, x}, nil
		})
		if err != nil {
			return nil, err
		}
		var mapping pyvalue.Mapping
		for k, e := range entries {
			pair := e.([2]any)
			if k > 0 && !(mapping.Keys[k-1].(string) < pair[0].(string)) {
				return nil, errNotValue
			}
			mapping.Keys = append(mapping.Keys, pair[0])
			mapping.Vals = append(mapping.Vals, pair[1])
		}
		return mapping, nil
	}
	return nil, errNotValue
}

// ldexp is math.ldexp of Python, sig · 2^exp, sig converted to a float
// first.
func ldexp(sig, exp *big.Int) (float64, error) {
	f, _ := new(big.Float).SetInt(sig).Float64()
	if math.IsInf(f, 0) {
		return 0, &pyvalue.Error{Class: "OverflowError", Msg: "int too large to convert to float"}
	}
	if f == 0 {
		return 0, nil
	}
	const bound = 1 << 20
	e := bound
	if exp.IsInt64() && exp.Int64() < bound && exp.Int64() > -bound {
		e = int(exp.Int64())
	} else if exp.Sign() < 0 {
		e = -bound
	}
	r := math.Ldexp(f, e)
	if math.IsInf(r, 0) {
		return 0, &pyvalue.Error{Class: "OverflowError", Msg: "math range error"}
	}
	return r, nil
}

func (v *values) sequence(item func() (any, error)) ([]any, error) {
	if _, err := v.take(kindPunct, "["); err != nil {
		return nil, err
	}
	out := []any{}
	if t, ok := v.peek(); ok && t.kind != kindHole && t.val == "]" {
		v.k++
		return out, nil
	}
	for {
		x, err := item()
		if err != nil {
			return nil, err
		}
		out = append(out, x)
		t, err := v.take(kindPunct)
		if err != nil {
			return nil, err
		}
		if t.val == "]" {
			return out, nil
		}
		if t.val != "," {
			return nil, errNotValue
		}
	}
}

func (v *values) integer() (*big.Int, error) {
	if t, ok := v.peek(); ok && t.kind == kindNum && pyunicode.StrIsDigit(t.val) {
		v.k++
		return pyInt(t.val)
	}
	for _, step := range []struct {
		k kind
		v string
	}{{kindPunct, "("}, {kindOp, "-"}} {
		if _, err := v.take(step.k, step.v); err != nil {
			return nil, err
		}
	}
	n, err := v.take(kindNum)
	if err != nil {
		return nil, err
	}
	if _, err := v.take(kindPunct, ")"); err != nil {
		return nil, err
	}
	if !pyunicode.StrIsDigit(n.val) {
		return nil, errNotValue
	}
	i, err := pyInt(n.val)
	if err != nil {
		return nil, err
	}
	if i.Sign() == 0 {
		return nil, errNotValue
	}
	return i.Neg(i), nil
}

// pyInt is int(s) of a string of digits, as Python reads it.
func pyInt(s string) (*big.Int, error) {
	n := new(big.Int)
	for _, r := range s {
		d, ok := pyunicode.Decimal(r)
		if !ok {
			return nil, pyvalue.ValueError("invalid literal for int() with base 10: %s", pyvalue.StrRepr(s))
		}
		n.Mul(n, big.NewInt(10)).Add(n, big.NewInt(int64(d)))
	}
	return n, nil
}

func (v *values) boolean() (bool, error) {
	t, err := v.take(kindID)
	if err != nil {
		return false, err
	}
	switch t.val {
	case v.m.syntax.true:
		return true, nil
	case v.m.syntax.false:
		return false, nil
	}
	return false, errNotValue
}

var upperHexByte = regexp.MustCompile(`^0x[0-9A-F]{2}$`)

func (v *values) string() (any, error) {
	if t, ok := v.peek(); ok && t.kind == kindString {
		v.k++
		return t.val, nil
	}
	if v.m.prover != target.NameIsabelle {
		return nil, errNotValue
	}
	bytes, err := v.sequence(func() (any, error) {
		if _, err := v.take(kindID, "CHR"); err != nil {
			return nil, err
		}
		n, err := v.take(kindNum)
		if err != nil {
			return nil, err
		}
		if !upperHexByte.MatchString(n.val) {
			return nil, markerError("holds CHR %s, which the markers write as CHR 0xHH", n.val)
		}
		b, _ := new(big.Int).SetString(n.val[2:], 16)
		return byte(b.Int64()), nil
	})
	if err != nil {
		return nil, err
	}
	raw := make([]byte, len(bytes))
	for k, b := range bytes {
		raw[k] = b.(byte)
	}
	if !utf8.Valid(raw) {
		return nil, markerError("holds a list of bytes that is no UTF-8")
	}
	text := string(raw)
	if isabelleQuotable(text) {
		return nil, markerError("holds the string %s as a list of bytes, which the markers write in quotes", pyvalue.StrRepr(text))
	}
	return text, nil
}
