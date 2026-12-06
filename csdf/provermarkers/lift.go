package provermarkers

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/pyjson"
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
	hole       *big.Int
	start, end int
}

// valueIs is whether the token's value is s, whatever its kind.
func (t token) valueIs(s string) bool { return t.kind != tHole && t.value == s }

func (t token) punct(s string) bool { return t.kind == tPunct && strings.Contains(s, t.value) }

// Lift is the FORM atom spells: a marker, or a conjunction of markers and
// other atoms; nil for an opaque atom.
func (g *Glue) Lift(atom pyjson.Value) (pyjson.Value, error) {
	seq, err := flatten(atom)
	if err != nil {
		return nil, err
	}
	p, err := pyjson.GetItem(atom, "primed")
	if err != nil {
		return nil, err
	}
	ps, err := pyjson.Iter(p)
	if err != nil {
		return nil, err
	}
	primed := pyjson.List(append([]pyjson.Value{}, ps...))
	var joined strings.Builder
	for _, x := range seq {
		if !x.isHole() {
			joined.WriteString(x.ch)
		}
	}
	if !strings.Contains(joined.String(), Prefix) {
		return g.conjunctionOfAtoms(seq, primed)
	}
	wrap := func(err error) error {
		if IsMarkerError(err) {
			return markerError(fmt.Sprintf("the atom %s %s", pyjson.StrRepr(shown(seq)), err.(*pyjson.Error).Msg))
		}
		return err
	}
	tokens, err := g.scan(seq)
	if err != nil {
		return nil, wrap(err)
	}
	var reserved []token
	for _, t := range tokens {
		if t.kind == tID && strings.HasPrefix(t.value, Prefix) {
			reserved = append(reserved, t)
		}
	}
	if len(reserved) == 0 {
		return nil, nil
	}
	for _, t := range reserved {
		if _, ok := g.bySpelling[t.value]; !ok {
			return nil, markerError(fmt.Sprintf("the atom %s applies %s, which is no constant of the %s markers: the constants are %s",
				pyjson.StrRepr(shown(seq)), t.value, g.prover, strings.Join(sortedKeys(g.bySpelling), ", ")))
		}
	}
	form, err := g.liftTokens(seq, tokens, primed)
	if err != nil {
		return nil, wrap(err)
	}
	return form, nil
}

func (g *Glue) liftTokens(seq []item, tokens []token, primed pyjson.List) (pyjson.Value, error) {
	if err := checkBalanced(tokens); err != nil {
		return nil, err
	}
	l := &lifter{g: g, seq: seq, t: tokens, primed: primed}
	// Every application of a reserved constant has the shape of its
	// construct, wherever it stands; where it stands only decides whether
	// it is lifted.
	for k, t := range tokens {
		if t.kind == tID && strings.HasPrefix(t.value, Prefix) {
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
	for _, t := range top {
		if (t.kind == tID || t.kind == tOp) && g.s.looser[t.value] {
			return true
		}
	}
	return false
}

func (g *Glue) conjoins(top []token) bool {
	for _, t := range top {
		if t.kind == tOp && t.value == g.s.conjunction {
			return true
		}
	}
	return false
}

// conjunctionOfAtoms is the conjunction of atoms seq, holding no marker,
// spells at its top; nil when it is none or the markers cannot read it.
func (g *Glue) conjunctionOfAtoms(seq []item, primed pyjson.List) (pyjson.Value, error) {
	tokens, err := g.scan(seq)
	if err == nil {
		err = checkBalanced(tokens)
	}
	if err != nil {
		if IsMarkerError(err) {
			return nil, nil
		}
		return nil, err
	}
	top := topLevel(tokens)
	if !g.conjoins(top) || g.looserAtTop(top) {
		return nil, nil
	}
	form, err := (&lifter{g: g, seq: seq, t: tokens, primed: primed}).expr(0, len(tokens))
	if err != nil {
		if IsMarkerError(err) {
			return nil, nil
		}
		return nil, err
	}
	return form, nil
}

func join(seq []item, a, b int) (string, error) {
	if b > len(seq) {
		b = len(seq)
	}
	var s strings.Builder
	for k := a; k < b; k++ {
		if seq[k].isHole() {
			return "", pyjson.Errorf("TypeError", "sequence item %d: expected str instance, int found", k-a)
		}
		s.WriteString(seq[k].ch)
	}
	return s.String(), nil
}

var hexPair = regexp.MustCompile(`^[0-9a-f]{2}$`)

func (g *Glue) scan(seq []item) ([]token, error) {
	var tokens []token
	i, n := 0, len(seq)
	isStr := func(j int) bool { return !seq[j].isHole() }
	for i < n {
		x := seq[i]
		if x.isHole() {
			tokens = append(tokens, token{kind: tHole, hole: x.hole, start: i, end: i + 1})
			i++
			continue
		}
		r, _ := utf8.DecodeRuneInString(x.ch)
		switch {
		case pyjson.IsSpace(r):
			i++
		case strings.Contains("()[],", x.ch):
			tokens = append(tokens, token{kind: tPunct, value: x.ch, start: i, end: i + 1})
			i++
		case g.prover == "isabelle" && x.ch == "'" && isText(seq, i+1, "'"):
			j := i + 2
			for j < n && !(seq[j].is("'") && isText(seq, j+1, "'")) {
				if seq[j].isHole() {
					return nil, markerError("holds a hole in a string")
				}
				j++
			}
			if j >= n {
				return nil, markerError("holds an unclosed string")
			}
			text, _ := join(seq, i+2, j)
			if !isabelleQuotable(text) {
				return nil, markerError(fmt.Sprintf("holds the string ''%s'', which the markers write as the list of its bytes, [CHR 0x.., ...]: only printable ASCII but quotes and backslashes is written in quotes", text))
			}
			tokens = append(tokens, token{kind: tString, value: text, start: i, end: j + 2})
			i = j + 2
		case g.prover == "lean" && x.ch == `"`:
			j := i + 1
			var chs strings.Builder
			for j < n && !seq[j].is(`"`) {
				if seq[j].isHole() {
					return nil, markerError("holds a hole in a string")
				}
				if seq[j].ch == `\` {
					if esc, ok := at(seq, j+1); ok && (esc.is(`"`) || esc.is(`\`)) {
						chs.WriteString(esc.ch)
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
			v, err := join(seq, i, j+1)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token{kind: tOp, value: v, start: i, end: j + 1})
			i = j + 1
		case pyjson.IsAlpha(r) || x.ch == "_":
			j := i + 1
			for j < n && isStr(j) && (isAlnumStr(seq[j].ch) || strings.Contains("_'.", seq[j].ch)) {
				j++
			}
			v, _ := join(seq, i, j)
			tokens = append(tokens, token{kind: tID, value: v, start: i, end: j})
			i = j
		case pyjson.IsDigit(r):
			j := i + 1
			for j < n && isStr(j) && isAlnumStr(seq[j].ch) {
				j++
			}
			v, _ := join(seq, i, j)
			tokens = append(tokens, token{kind: tNum, value: v, start: i, end: j})
			i = j
		case strings.Contains(operatorChars, x.ch):
			j := i + 1
			for j < n && isStr(j) && strings.Contains(operatorChars, seq[j].ch) {
				j++
			}
			v, _ := join(seq, i, j)
			tokens = append(tokens, token{kind: tOp, value: v, start: i, end: j})
			i = j
		default:
			tokens = append(tokens, token{kind: tOp, value: x.ch, start: i, end: i + 1})
			i++
		}
	}
	return tokens, nil
}

func isAlnumStr(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return pyjson.IsAlnum(r)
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
			if len(stack) == 0 {
				return markerError("holds an unbalanced bracket")
			}
			open := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if map[string]string{"(": ")", "[": "]"}[open] != t.value {
				return markerError("holds an unbalanced bracket")
			}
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
	primed pyjson.List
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
	for _, s := range out {
		if s.a == s.b {
			return nil, markerError("holds a conjunction of an empty operand")
		}
	}
	return out, nil
}

func (l *lifter) startsMarker(a int) bool {
	return l.t[a].kind == tID && strings.HasPrefix(l.t[a].value, Prefix)
}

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

func (l *lifter) expr(a, b int) (pyjson.Value, error) {
	operands, err := l.conjuncts(a, b)
	if err != nil {
		return nil, err
	}
	if len(operands) == 1 {
		return l.operand(a, b)
	}
	out := pyjson.List{}
	for _, s := range operands {
		f, err := l.operand(s.a, s.b)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return pyjson.NewObject("and", out), nil
}

func (l *lifter) operand(a, b int) (pyjson.Value, error) {
	if l.startsMarker(a) {
		c := l.g.bySpelling[l.t[a].value]
		if c.term {
			return nil, markerError(fmt.Sprintf("applies %s where a conjunct stands: want %s, a TERM, where a TERM stands", l.t[a].value, l.signature(c)))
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
		for _, s := range inner {
			if l.startsMarker(s.a) {
				return l.expr(a+1, b-1)
			}
		}
		return pyjson.NewObject("atom", l.atom(a+1, b-1)), nil
	}
	return pyjson.NewObject("atom", l.atom(a, b)), nil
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

func (l *lifter) atom(a, b int) pyjson.Value {
	start, end := l.t[a].start, l.t[b-1].end
	if end > len(l.seq) {
		end = len(l.seq)
	}
	text, holes := unflatten(strip(l.seq[start:end]))
	return pyjson.NewObject("text", text, "holes", holes, "primed", l.primed)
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
			return nil, markerError(fmt.Sprintf("holds %s where an argument is wanted", pyjson.StrRepr(t.value)))
		default:
			end = k + 1
		}
		out = append(out, span{k, end})
		k = end
	}
	return out, nil
}

func (l *lifter) construct(a, b int) (pyjson.Value, error) {
	c := l.g.bySpelling[l.t[a].value]
	name := l.t[a].value
	args, err := l.groups(a+1, b)
	if err != nil {
		return nil, err
	}
	want := len(c.shapes)
	if c.hasRest {
		want++
	}
	if len(args) != want {
		return nil, markerError(fmt.Sprintf("applies %s to %d arguments, but it takes %d: want %s", name, len(args), want, l.signature(c)))
	}
	values, err := l.arguments(c, args)
	if err != nil {
		if IsMarkerError(err) {
			return nil, markerError(fmt.Sprintf("applies %s to arguments of another shape: want %s", name, l.signature(c)))
		}
		return nil, err
	}
	for i, s := range c.shapes {
		if s != argBindings {
			continue
		}
		bs := values[i].(pyjson.List)
		seen := map[string]bool{}
		for _, b := range bs {
			h, _ := b.(*pyjson.Object).Get("hole")
			seen[h.(*big.Int).String()] = true
		}
		if len(seen) != len(bs) {
			return nil, markerError(fmt.Sprintf("applies %s binding a hole twice: want %s, each hole bound once", name, l.signature(c)))
		}
	}
	if c.fields == nil {
		return pyjson.NewObject(c.name, pyjson.List(values)), nil
	}
	o := pyjson.NewObject()
	for i, f := range c.fields {
		if i < len(values) {
			o.Set(f, values[i])
		}
	}
	return pyjson.NewObject(c.name, o), nil
}

func (l *lifter) arguments(c *construct, args []span) ([]pyjson.Value, error) {
	var values []pyjson.Value
	for i, s := range c.shapes {
		v, err := l.arg(s, args[i].a, args[i].b)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	if c.hasRest {
		last := args[len(args)-1]
		items, err := l.items(last.a, last.b, "[", "]")
		if err != nil {
			return nil, err
		}
		var rest []pyjson.Value
		for _, it := range items {
			v, err := l.arg(c.rest, it.a, it.b)
			if err != nil {
				return nil, err
			}
			rest = append(rest, v)
		}
		if len(rest) < c.least {
			return nil, errShape
		}
		values = append(values, rest...)
	}
	return values, nil
}

func (l *lifter) signature(c *construct) string {
	words := []string{c.spellings[l.g.prover]}
	for _, s := range c.shapes {
		words = append(words, strings.ToUpper(s))
	}
	if c.hasRest {
		words = append(words, "["+strings.ToUpper(c.rest)+", ...]")
	}
	return strings.Join(words, " ")
}

// items are the items of the list from a to b, split at its top-level
// commas; a tuple's, given its brackets.
func (l *lifter) items(a, b int, opening, closingBracket string) ([]span, error) {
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
	for _, s := range out {
		if s.a == s.b {
			return nil, errShape
		}
	}
	return out, nil
}

func (l *lifter) hole(a, b int) (*big.Int, error) {
	if b-a != 1 || l.t[a].kind != tHole {
		return nil, errShape
	}
	return l.t[a].hole, nil
}

func (l *lifter) arg(shape string, a, b int) (pyjson.Value, error) {
	switch shape {
	case argTerm:
		if b-a == 1 && l.t[a].kind == tHole {
			return pyjson.NewObject("arg", l.t[a].hole), nil
		}
		enclosed, err := l.enclosed(a, b)
		if err != nil {
			return nil, err
		}
		if !enclosed {
			return nil, errShape
		}
		if l.startsMarker(a+1) && l.g.bySpelling[l.t[a+1].value].term {
			return l.construct(a+1, b-1)
		}
		v, ok, err := (&values{g: l.g, t: l.t[a+1 : b-1]}).read()
		if err != nil {
			return nil, err
		}
		if ok {
			return pyjson.NewObject("value", v), nil
		}
		return pyjson.NewObject("term", l.atom(a+1, b-1)), nil
	case argString:
		s, ok, err := (&values{g: l.g, t: l.t[a:b]}).wholeString()
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errShape
		}
		return s, nil
	case argHole:
		h, err := l.hole(a, b)
		if err != nil {
			return nil, err
		}
		return h, nil
	case argHoles:
		items, err := l.items(a, b, "[", "]")
		if err != nil {
			return nil, err
		}
		out := pyjson.List{}
		for _, it := range items {
			h, err := l.hole(it.a, it.b)
			if err != nil {
				return nil, err
			}
			out = append(out, h)
		}
		return out, nil
	case argPairs:
		items, err := l.items(a, b, "[", "]")
		if err != nil {
			return nil, err
		}
		out := pyjson.List{}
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
			pair := pyjson.List{}
			for _, p := range inner {
				h, err := l.hole(p.a, p.b)
				if err != nil {
					return nil, err
				}
				pair = append(pair, h)
			}
			out = append(out, pair)
		}
		return out, nil
	case argBindings:
		items, err := l.items(a, b, "[", "]")
		if err != nil {
			return nil, err
		}
		out := pyjson.List{}
		for _, it := range items {
			enclosed, err := l.enclosed(it.a, it.b)
			if err != nil {
				return nil, err
			}
			if !enclosed {
				return nil, errShape
			}
			inner, err := l.items(it.a, it.b, "(", ")")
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
			var primed pyjson.Value = false
			if h.IsInt64() && h.Int64() < int64(len(l.primed)) {
				primed = l.primed[h.Int64()]
			}
			term, err := l.arg(argTerm, inner[1].a, inner[1].b)
			if err != nil {
				return nil, err
			}
			out = append(out, pyjson.NewObject("hole", h, "primed", primed, "term", term))
		}
		if len(out) == 0 {
			return nil, errShape
		}
		return out, nil
	case argForm:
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

func (l *lifter) itemsOfTuple(a, b int) []span {
	var out []span
	start := a + 1
	for k := a + 1; k < b-1; k++ {
		if l.t[k].kind == tPunct && l.t[k].value == "," {
			out = append(out, span{start, k})
			start = k + 1
		}
	}
	return append(out, span{start, b - 1})
}

// values reads a literal from tokens, as Glue.literal writes it.
type values struct {
	g *Glue
	t []token
	k int
}

// errNotValue is tokens that are no literal.
var errNotValue = errors.New("no value")

func (v *values) read() (pyjson.Value, bool, error) {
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

func (v *values) take(kind tokenKind, value string, anyValue bool) (token, error) {
	t, ok := v.peek()
	if !ok || t.kind != kind || !anyValue && t.value != value {
		return token{}, errNotValue
	}
	v.k++
	return t, nil
}

func (v *values) value() (pyjson.Value, error) {
	t, err := v.take(tID, "", true)
	if err != nil {
		return nil, err
	}
	val := v.g.s.val
	switch t.value {
	case val + "ValInt":
		return v.integer()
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
			return -f, nil
		}
		return f, nil
	case val + "ValString":
		return v.string()
	case val + "ValArray":
		items, err := v.sequence(v.value)
		if err != nil {
			return nil, err
		}
		return pyjson.Tuple(items), nil
	case val + "ValDict":
		entries, err := v.sequence(func() (pyjson.Value, error) {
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
			return pyjson.Entry{Key: key, Value: x}, nil
		})
		if err != nil {
			return nil, err
		}
		es := make([]pyjson.Entry, len(entries))
		for i, e := range entries {
			es[i] = e.(pyjson.Entry)
			if i > 0 && es[i-1].Key.(string) >= es[i].Key.(string) {
				return nil, errNotValue
			}
		}
		return pyjson.NewMap(es), nil
	}
	return nil, errNotValue
}

// ldexp is math.ldexp(sig, exp) as Python evaluates it.
func ldexp(sig, exp *big.Int) (float64, error) {
	f, _ := new(big.Float).SetInt(sig).Float64()
	if math.IsInf(f, 0) {
		return 0, pyjson.Errorf("OverflowError", "int too large to convert to float")
	}
	if f == 0 {
		return 0, nil
	}
	if !exp.IsInt64() || exp.Int64() > 1<<20 || exp.Int64() < -(1<<20) {
		if exp.Sign() > 0 {
			return 0, pyjson.Errorf("OverflowError", "math range error")
		}
		return 0, nil
	}
	r := math.Ldexp(f, int(exp.Int64()))
	if math.IsInf(r, 0) {
		return 0, pyjson.Errorf("OverflowError", "math range error")
	}
	return r, nil
}

func (v *values) sequence(item func() (pyjson.Value, error)) ([]pyjson.Value, error) {
	if _, err := v.take(tPunct, "[", false); err != nil {
		return nil, err
	}
	out := []pyjson.Value{}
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

func (v *values) integer() (*big.Int, error) {
	if t, ok := v.peek(); ok && t.kind == tNum && pyjson.IsDigits(t.value) {
		v.k++
		return pyjson.ParseInt(t.value)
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
	if !pyjson.IsDigits(t.value) {
		return nil, errNotValue
	}
	n, err := pyjson.ParseInt(t.value)
	if err != nil {
		return nil, err
	}
	if n.Sign() == 0 {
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
	bytes, err := v.sequence(func() (pyjson.Value, error) {
		if _, err := v.take(tID, "CHR", false); err != nil {
			return nil, err
		}
		t, err := v.take(tNum, "", true)
		if err != nil {
			return nil, err
		}
		if !chrHex.MatchString(t.value) {
			return nil, markerError(fmt.Sprintf("holds CHR %s, which the markers write as CHR 0xHH", t.value))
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
	text := string(bs)
	if isabelleQuotable(text) {
		return "", markerError(fmt.Sprintf("holds the string %s as a list of bytes, which the markers write in quotes", pyjson.StrRepr(text)))
	}
	return text, nil
}
