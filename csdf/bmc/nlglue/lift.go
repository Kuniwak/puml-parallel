package nlglue

import (
	"iter"
	"math/big"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/difflib"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// lift is the FORM text, holding a bracket, is exactly the rendering of;
// nil, ok false for one atom whose rendering is not its text. Any other
// text is an error.
func (s *spelling) lift(text string, primed any) (form any, ok bool, err error) {
	p, err := newParser(s, text, primed)
	if err != nil {
		return nil, false, err
	}
	shaped := false
	var readings []any
	for f, end := range p.top() {
		if end != len(p.s) {
			continue
		}
		t, err := s.text(f)
		if err != nil {
			return nil, false, err
		}
		if t == text {
			if !slices.ContainsFunc(readings, func(r any) bool { return pyvalue.Equal(r, f) }) {
				readings = append(readings, f)
			}
			if len(readings) > 1 {
				break
			}
			continue
		}
		shaped = shaped || !holdsMarker(f)
	}
	shown := pyvalue.StrRepr(holePattern.ReplaceAllLiteralString(text, "$"))
	if len(readings) > 1 {
		parts := make([]string, len(readings))
		for k, r := range readings {
			parts[k] = pyvalue.Dumps(r)
		}
		return nil, false, pyvalue.ValueError("the clause %s has more than one reading in the %s glue: %s", shown, s.language, strings.Join(parts, "; "))
	}
	if len(readings) == 1 {
		if bindsAHoleTwice(readings[0]) {
			return nil, false, pyvalue.ValueError("the clause %s binds a hole twice in a let: the %s glue reads a let of each hole bound once", shown, s.language)
		}
		return readings[0], true, nil
	}
	if shaped {
		return nil, false, nil
	}
	if strings.Contains(text, s.p.Marker[0]) || strings.Contains(text, s.p.Marker[1]) {
		return nil, false, pyvalue.ValueError("%s", s.nearMiss(text))
	}
	return nil, false, pyvalue.ValueError("the clause %s holds a bracket of the %s glue but is not of the shape of a clause: its conjuncts, each %s %s or %s %s, joined by %s",
		shown, s.language, s.p.Atom[0], s.p.Atom[1], s.p.Marker[0], s.p.Marker[1], pyvalue.StrRepr(s.p.Conjunction))
}

// nearMiss says why text, holding a marker bracket, is no marker: the
// brackets are reserved for markers, and the construct whose phrase is
// nearest the bracketed text.
func (s *spelling) nearMiss(text string) string {
	opening, closing := s.p.Marker[0], s.p.Marker[1]
	rs := []rune(text)
	var inner []rune
	if start := strings.Index(text, opening); start >= 0 {
		inner = []rune(text[start+len(opening):])
	} else {
		end := runeIndex(rs, []rune(closing))
		if end < 0 {
			end = len(rs) - 1
		}
		inner = rs[:end]
	}
	before, _, _ := strings.Cut(string(inner), closing)
	a := []rune(holePattern.ReplaceAllLiteralString(before, ""))
	var nearest construct
	best := -1.0
	for _, c := range s.constructs {
		var b strings.Builder
		for _, t := range c.tokens {
			if t.isText() {
				b.WriteString(t.text)
			}
		}
		if r := difflib.Ratio(a, []rune(b.String())); r > best {
			best, nearest = r, c
		}
	}
	return "the atom " + pyvalue.StrRepr(holePattern.ReplaceAllLiteralString(text, "$")) + " holds " + opening + closing + ", which the " + s.language +
		" glue reserves for its markers, but is no phrase of a construct: nearest is the construct " + nearest.Name + ", written " +
		opening + nearest.Templates[s.language] + closing
}

func runeIndex(rs, sub []rune) int {
	for i := 0; i+len(sub) <= len(rs); i++ {
		if slices.Equal(rs[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

// parser reads the forms a text may be the rendering of, by the templates
// of a spelling (csdfbmc.nl_glue._Parser).
type parser struct {
	g      *spelling
	s      []rune
	primed pyvalue.List
	p      punct
}

// punct is the punctuation of a spelling, in runes.
type punct struct {
	marker, atom, group, name, list [2][]rune
	conjunction, separator          []rune
	alternative                     []rune
}

func pair(p [2]string) [2][]rune { return [2][]rune{[]rune(p[0]), []rune(p[1])} }

func newParser(g *spelling, text string, primed any) (*parser, error) {
	ps, err := pyvalue.Items(primed)
	if err != nil {
		return nil, err
	}
	return &parser{g: g, s: []rune(text), primed: pyvalue.List(slices.Clone(ps)), p: punct{
		marker: pair(g.p.Marker), atom: pair(g.p.Atom), group: pair(g.p.Group), name: pair(g.p.Name), list: pair(g.p.List),
		conjunction: []rune(g.p.Conjunction), separator: []rune(g.p.Separator), alternative: []rune(g.p.Alternative)}}, nil
}

func (p *parser) at(i int, w []rune) bool {
	return i >= 0 && i+len(w) <= len(p.s) && slices.Equal(p.s[i:i+len(w)], w)
}

func (p *parser) top() iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		for items, j := range p.items(0) {
			var f any = pyvalue.Obj(string(forms.And), pyvalue.List(items))
			if len(items) == 1 {
				f = items[0]
			}
			if !yield(f, j) {
				return
			}
		}
	}
}

func (p *parser) items(i int) iter.Seq2[[]any, int] {
	return func(yield func([]any, int) bool) {
		for first, j := range p.item(i, p.g.nests) {
			if !yield([]any{first}, j) {
				return
			}
			if p.at(j, p.p.conjunction) {
				for rest, k := range p.items(j + len(p.p.conjunction)) {
					if !yield(append([]any{first}, rest...), k) {
						return
					}
				}
			}
		}
	}
}

// item is the forms of an item at i: an atom, a group or a marker, or, if
// conjunct, an atom or a marker only.
func (p *parser) item(i int, conjunct bool) iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		switch {
		case p.at(i, p.p.atom[0]):
			var text []rune
			var end int
			var ok bool
			if p.g.nests {
				text, end, ok = p.atomAt(i)
			} else {
				text, end, ok = p.enclosed(p.p.atom, i)
			}
			if ok {
				t, h := split(string(text))
				yield(pyvalue.Obj(string(forms.Atom), pyvalue.Obj("text", t, "holes", h, "primed", slices.Clone(p.primed))), end)
			}
		case p.at(i, p.p.group[0]) && !conjunct:
			for items, j := range p.items(i + len(p.p.group[0])) {
				if len(items) > 1 && p.at(j, p.p.group[1]) {
					if !yield(pyvalue.Obj(string(forms.And), pyvalue.List(items)), j+len(p.p.group[1])) {
						return
					}
				}
			}
		case p.at(i, p.p.marker[0]):
			for _, c := range p.g.constructs {
				if c.Term {
					continue
				}
				for _, c := range c.phrases() {
					for args, j := range p.tokens(c, 0, i+len(p.p.marker[0]), nil) {
						if p.at(j, p.p.marker[1]) {
							if !yield(formOf(c, args), j+len(p.p.marker[1])) {
								return
							}
						}
					}
				}
			}
		}
	}
}

func formOf(c construct, args pyvalue.List) any {
	if c.Fields == nil {
		return pyvalue.Obj(c.Name, args)
	}
	fields := &pyvalue.Object{}
	for k, f := range c.Fields {
		if k < len(args) {
			fields.Set(f, args[k])
		}
	}
	return pyvalue.Obj(c.Name, fields)
}

func (p *parser) enclosed(pr [2][]rune, i int) ([]rune, int, bool) {
	if !p.at(i, pr[0]) {
		return nil, 0, false
	}
	from := i + len(pr[0])
	end := runeIndex(p.s[from:], pr[1])
	if end < 0 {
		return nil, 0, false
	}
	return p.s[from : from+end], from + end + len(pr[1]), true
}

// atomAt is the text of the atom whose brackets open at i, balanced by
// kind, and where it ends.
func (p *parser) atomAt(i int) ([]rune, int, bool) {
	opening, closing := p.g.p.Atom[0], p.g.p.Atom[1]
	depth, j := 0, i
	for _, t := range p.g.scan(p.s[i:]) {
		if t == "" {
			j++
		} else {
			j += len([]rune(t))
		}
		switch t {
		case opening:
			depth++
		case closing:
			depth--
			if depth == 0 {
				return p.s[i+len(p.p.atom[0]) : j-len(p.p.atom[1])], j, true
			}
		}
	}
	return nil, 0, false
}

func (p *parser) name(i int) (string, int, bool) {
	got, j, ok := p.enclosed(p.p.name, i)
	if !ok {
		return "", 0, false
	}
	if p.g.nests {
		for _, t := range p.g.brackets {
			if strings.Contains(string(got), t) {
				return "", 0, false
			}
		}
	}
	return string(got), j, true
}

// literal is where tok, a template's text, ends when it starts at i, after
// the space that ends a hole just before it, if it starts with a letter.
func (p *parser) literal(tok string, i int) (int, bool) {
	t := []rune(tok)
	if p.at(i, t) {
		return i + len(t), true
	}
	first := ' '
	if len(t) > 0 {
		first = t[0]
	}
	if i > 0 && i <= len(p.s) && p.s[i-1] == holeClose && letter(first) && p.at(i, append([]rune{' '}, t...)) {
		return i + len(t) + 1, true
	}
	return 0, false
}

// term is the TERMs at i: a hole, a literal, or an index or a field, whose
// template may start with a TERM of its own, read as a primary extended
// by such templates.
func (p *parser) term(i int) iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		for t, j := range p.primary(i) {
			for e, k := range p.extended(t, j) {
				if !yield(e, k) {
					return
				}
			}
		}
	}
}

func (p *parser) primary(i int) iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		if h, j, ok := p.hole(i); ok {
			yield(pyvalue.Obj(string(forms.Arg), h), j)
			return
		}
		if v, j, ok := pyvalue.Scan(p.s, i); ok && scalar(v) {
			if !yield(pyvalue.Obj(string(forms.Value), v), j) {
				return
			}
		}
		for _, c := range p.g.constructs {
			if c.Term && (len(c.tokens) == 0 || c.tokens[0].arg != 0) {
				for args, j := range p.tokens(c, 0, i, nil) {
					if !yield(formOf(c, args), j) {
						return
					}
				}
			}
		}
	}
}

func (p *parser) extended(t any, i int) iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		if !yield(t, i) {
			return
		}
		for _, c := range p.g.constructs {
			if c.Term && len(c.tokens) > 0 && c.tokens[0].arg == 0 {
				for args, j := range p.tokens(c, 1, i, []placed{{0, t}}) {
					for e, k := range p.extended(formOf(c, args), j) {
						if !yield(e, k) {
							return
						}
					}
				}
			}
		}
	}
}

// placed is an argument and its index.
type placed struct {
	at  int
	arg any
}

func ordered(ps []placed) pyvalue.List {
	ps = slices.Clone(ps)
	slices.SortStableFunc(ps, func(a, b placed) int { return a.at - b.at })
	out := make(pyvalue.List, len(ps))
	for k, x := range ps {
		out[k] = x.arg
	}
	return out
}

func (p *parser) tokens(c construct, t, i int, args []placed) iter.Seq2[pyvalue.List, int] {
	return func(yield func(pyvalue.List, int) bool) {
		p.tokensInto(c, t, i, args, yield)
	}
}

// tokensInto yields the arguments of c read from its token t at i on; it
// is false when yield asked to stop.
func (p *parser) tokensInto(c construct, t, i int, args []placed, yield func(pyvalue.List, int) bool) bool {
	if t == len(c.tokens) {
		return yield(ordered(args), i)
	}
	tok := c.tokens[t]
	switch {
	case tok.isText():
		if j, ok := p.literal(tok.text, i); ok {
			return p.tokensInto(c, t+1, j, args, yield)
		}
		return true
	case tok.arg == restToken:
		joiner := p.p.separator
		if c.Rest == argString {
			joiner = p.p.alternative
		}
		for rest, j := range p.rest(c.Rest, joiner, i, true) {
			if len(rest) >= c.Least {
				more := slices.Clone(args)
				for k, a := range rest {
					more = append(more, placed{len(c.Shapes) + k, a})
				}
				if !p.tokensInto(c, t+1, j, more, yield) {
					return false
				}
			}
		}
		return true
	}
	for a, j := range p.arg(c.Shapes[tok.arg], i) {
		if !p.tokensInto(c, t+1, j, append(slices.Clone(args), placed{tok.arg, a}), yield) {
			return false
		}
	}
	return true
}

func (p *parser) rest(shape string, joiner []rune, i int, first bool) iter.Seq2[[]any, int] {
	return func(yield func([]any, int) bool) {
		if first && !yield(nil, i) {
			return
		}
		start := i
		if !first {
			if !p.at(i, joiner) {
				return
			}
			start = i + len(joiner)
		}
		for a, j := range p.arg(shape, start) {
			if !yield([]any{a}, j) {
				return
			}
			for more, k := range p.rest(shape, joiner, j, false) {
				if len(more) > 0 {
					if !yield(append([]any{a}, more...), k) {
						return
					}
				}
			}
		}
	}
}

func (p *parser) arg(shape string, i int) iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		switch shape {
		case argTerm:
			for t, j := range p.term(i) {
				if !yield(t, j) {
					return
				}
			}
		case argString:
			if n, j, ok := p.name(i); ok {
				yield(n, j)
			}
		case argHole:
			if h, j, ok := p.hole(i); ok {
				yield(h, j)
			}
		case argHoles:
			if hs, j, ok := p.list(i, p.hole); ok {
				yield(hs, j)
			}
		case argPairs:
			if ps, j, ok := p.list(i, func(k int) (any, int, bool) { return p.list(k, p.hole) }); ok {
				yield(ps, j)
			}
		case argBindings:
			if p.g.p.Binding != "" {
				for b, j := range p.bindings(i) {
					if !yield(b, j) {
						return
					}
				}
			}
		default:
			for f, j := range p.item(i, false) {
				if !yield(f, j) {
					return
				}
			}
		}
	}
}

// bindings is the bindings at i, one or more joined by the separator.
func (p *parser) bindings(i int) iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		for b, j := range p.binding(tokensOf(p.g.p.Binding), 0, i, nil, nil) {
			if !yield(pyvalue.List{b}, j) {
				return
			}
			if p.at(j, p.p.separator) {
				for more, k := range p.bindings(j + len(p.p.separator)) {
					if !yield(append(pyvalue.List{b}, more.(pyvalue.List)...), k) {
						return
					}
				}
			}
		}
	}
}

func (p *parser) binding(tokens []token, t, i int, h, term any) iter.Seq2[any, int] {
	return func(yield func(any, int) bool) {
		if t == len(tokens) {
			var primed any = false
			if n, ok := h.(pyvalue.Int).Small(); ok && n < len(p.primed) {
				primed = p.primed[n]
			}
			yield(pyvalue.Obj("hole", h, "primed", primed, "term", term), i)
			return
		}
		tok := tokens[t]
		switch {
		case tok.isText():
			if j, ok := p.literal(tok.text, i); ok {
				for b, k := range p.binding(tokens, t+1, j, h, term) {
					if !yield(b, k) {
						return
					}
				}
			}
		case tok.arg == 0:
			if x, j, ok := p.hole(i); ok {
				for b, k := range p.binding(tokens, t+1, j, x, term) {
					if !yield(b, k) {
						return
					}
				}
			}
		default:
			for x, j := range p.term(i) {
				for b, k := range p.binding(tokens, t+1, j, h, x) {
					if !yield(b, k) {
						return
					}
				}
			}
		}
	}
}

func (p *parser) list(i int, read func(int) (any, int, bool)) (any, int, bool) {
	opening, closing := p.p.list[0], p.p.list[1]
	if !p.at(i, opening) {
		return nil, 0, false
	}
	out, j := pyvalue.List{}, i+len(opening)
	if p.at(j, closing) {
		return out, j + len(closing), true
	}
	for {
		x, k, ok := read(j)
		if !ok {
			return nil, 0, false
		}
		out = append(out, x)
		j = k
		if p.at(j, closing) {
			return out, j + len(closing), true
		}
		if !p.at(j, p.p.separator) {
			return nil, 0, false
		}
		j += len(p.p.separator)
	}
}

func (p *parser) hole(i int) (any, int, bool) {
	if i >= len(p.s) || p.s[i] != holeOpen {
		return nil, 0, false
	}
	j := i + 1
	for j < len(p.s) && p.s[j] >= '0' && p.s[j] <= '9' {
		j++
	}
	if j == i+1 || j >= len(p.s) || p.s[j] != holeClose {
		return nil, 0, false
	}
	n, _ := new(big.Int).SetString(string(p.s[i+1:j]), 10)
	return pyvalue.Int{N: n}, j + 1, true
}

// bindsAHoleTwice says whether form holds a let binding one hole twice.
func bindsAHoleTwice(form any) bool {
	switch f := form.(type) {
	case pyvalue.List:
		return slices.ContainsFunc(f, bindsAHoleTwice)
	case *pyvalue.Object:
		if let, ok := f.Get("let"); ok {
			if lo, ok := let.(*pyvalue.Object); ok {
				if bs, ok := lo.Get("bindings"); ok && bs != nil {
					var holes []string
					for _, b := range bs.(pyvalue.List) {
						h, _ := pyvalue.Item(b, "hole")
						if k := pyvalue.KindKey(h); !slices.Contains(holes, k) {
							holes = append(holes, k)
						}
					}
					if len(holes) != len(bs.(pyvalue.List)) {
						return true
					}
				}
			}
		}
		return slices.ContainsFunc(f.Vals, bindsAHoleTwice)
	}
	return false
}

func holdsMarker(form any) bool {
	name, _, _ := pyvalue.OnlyKey(form)
	if name == forms.And {
		fs, _ := pyvalue.Item(form, string(forms.And))
		return slices.ContainsFunc(fs.(pyvalue.List), holdsMarker)
	}
	return name != forms.Atom
}
