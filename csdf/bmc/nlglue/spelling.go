package nlglue

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// The shapes of a construct's arguments (csdfbmc.construct_table).
const (
	argTerm     = "term"
	argString   = "string"
	argHole     = "hole"
	argHoles    = "holes"
	argPairs    = "pairs"
	argBindings = "bindings"
)

// escape is the character escaping a bracket token from marker version 2.
const escape = `\`

// A hole in the text the glue parses: a character of the private use area
// on each side of the index of the argument it reads.
const (
	holeOpen  = ''
	holeClose = ''
)

var holePattern = regexp.MustCompile("([0-9]+)")

// token is a piece of a template: a text, an argument (arg >= 0), or the
// rest of the arguments (arg -1).
type token struct {
	text string
	arg  int
}

func (t token) isText() bool { return t.arg == textToken }

const (
	textToken = -2
	restToken = -1
)

var placeholder = regexp.MustCompile(`\{([0-9]+|\.\.\.)\}`)

// tokensOf is template as tokens.
func tokensOf(template string) []token {
	var out []token
	at := 0
	for _, m := range placeholder.FindAllStringSubmatchIndex(template, -1) {
		if m[0] > at {
			out = append(out, token{template[at:m[0]], textToken})
		}
		if p := template[m[2]:m[3]]; p == "..." {
			out = append(out, token{arg: restToken})
		} else {
			n, _ := strconv.Atoi(p)
			out = append(out, token{arg: n})
		}
		at = m[1]
	}
	if at < len(template) {
		out = append(out, token{template[at:], textToken})
	}
	return out
}

// letter says whether r could continue a name (csdf/ident.IsRune), as
// Python's \w reads it.
func letter(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' }

// holeSpaces is text with one space after each hole before a letter.
func holeSpaces(text string) string {
	rs := []rune(text)
	var b strings.Builder
	for k, r := range rs {
		b.WriteRune(r)
		if r == holeClose && k+1 < len(rs) && letter(rs[k+1]) {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// construct is a construct of the table (csdfbmc.construct_table.Construct).
type construct struct {
	constructs.Row
	tokens []token
	// omitted are the tokens of the phrase leaving out the optional
	// arguments, nil for a construct of none.
	omitted []token
}

// phrases are c as each of its phrases reads: its own, then the one
// leaving out its optional arguments, if it has one.
func (c construct) phrases() []construct {
	if c.omitted == nil {
		return []construct{c}
	}
	return []construct{c, {Row: c.Row, tokens: c.omitted}}
}

// shapesOf is the shapes of n arguments of c, ok false when c takes no n
// arguments.
func (c construct) shapesOf(n int) ([]string, bool) {
	if c.Takes(n) {
		out := append([]string{}, c.Shapes[:min(n, len(c.Shapes))]...)
		for len(out) < n {
			out = append(out, c.Rest)
		}
		return out, true
	}
	return nil, false
}

// spelling is how the glue of language spells the forms in a marker
// version (csdfbmc.nl_glue.Spelling).
type spelling struct {
	language, version string
	p                 constructs.Punctuation
	constructs        []construct
	nests             bool
	brackets          []string
}

func newSpelling(language, version string) *spelling {
	p := constructs.Languages()[version][language]
	s := &spelling{language: language, version: version, p: p, nests: version != "1",
		brackets: []string{p.Atom[0], p.Atom[1], p.Marker[0], p.Marker[1], p.Group[0], p.Group[1], p.Name[0], p.Name[1]}}
	for _, r := range constructs.Rows() {
		c := construct{Row: r, tokens: tokensOf(r.Templates[language])}
		if t, ok := r.OmittedTemplates[language]; ok {
			c.omitted = tokensOf(t)
		}
		s.constructs = append(s.constructs, c)
	}
	return s
}

func (s *spelling) construct(name string) (construct, bool) {
	for _, c := range s.constructs {
		if c.Name == name {
			return c, true
		}
	}
	return construct{}, false
}

// bracketed says whether text holds a bracket s reserves, unescaped.
func (s *spelling) bracketed(text string) bool {
	if !s.nests {
		return strings.Contains(text, s.p.Marker[0]) || strings.Contains(text, s.p.Marker[1])
	}
	for _, t := range s.scan([]rune(text)) {
		if t != "" && !strings.HasPrefix(t, escape) {
			return true
		}
	}
	return false
}

// scan is the bracket tokens of rs from left to right, an escaped one with
// its escape, and every other character as "".
func (s *spelling) scan(rs []rune) []string {
	var out []string
	for i := 0; i < len(rs); {
		if t := s.bracketAt(rs, i, escape); t != "" {
			out = append(out, escape+t)
			i += len([]rune(t)) + 1
			continue
		}
		t := s.bracketAt(rs, i, "")
		out = append(out, t)
		if t == "" {
			i++
		} else {
			i += len([]rune(t))
		}
	}
	return out
}

func (s *spelling) bracketAt(rs []rune, i int, prefix string) string {
	for _, t := range s.brackets {
		if pyvalue.HasAt(rs, i, prefix+t) {
			return t
		}
	}
	return ""
}

// -- render -------------------------------------------------------------

// text is the text spelling form, each hole as the glue parses it.
func (s *spelling) text(form any) (string, error) {
	key, _, err := pyvalue.OnlyKey(form)
	if err != nil {
		return "", err
	}
	switch key {
	case forms.Atom:
		a, _ := pyvalue.Item(form, string(forms.Atom))
		t, err := joined(a)
		if err != nil {
			return "", err
		}
		if s.nests && s.bracketed(t) {
			return s.atom(t)
		}
		return t, nil
	case forms.And:
		t, err := s.conjuncts(form)
		return holeSpaces(t), err
	}
	t, err := s.item(form)
	return holeSpaces(t), err
}

func (s *spelling) conjuncts(form any) (string, error) {
	and, _ := pyvalue.Item(form, string(forms.And))
	fs, err := pyvalue.ArgList(and)
	if err != nil {
		return "", err
	}
	if s.nests {
		for _, f := range fs {
			k, _, err := pyvalue.OnlyKey(f)
			if err != nil {
				return "", err
			}
			if k == forms.And {
				return "", pyvalue.ValueError("the %s glue writes a conjunction of markers and atoms, not one holding a conjunction as a conjunct: %s", s.language, pyvalue.Repr(form))
			}
		}
	}
	parts := make([]string, len(fs))
	for k, f := range fs {
		if parts[k], err = s.item(f); err != nil {
			return "", err
		}
	}
	return strings.Join(parts, s.p.Conjunction), nil
}

func (s *spelling) item(form any) (string, error) {
	name, _, err := pyvalue.OnlyKey(form)
	if err != nil {
		return "", err
	}
	switch name {
	case forms.And:
		t, err := s.conjuncts(form)
		return s.p.Group[0] + t + s.p.Group[1], err
	case forms.Atom:
		a, _ := pyvalue.Item(form, string(forms.Atom))
		t, err := joined(a)
		if err != nil {
			return "", err
		}
		if s.nests {
			return s.atom(t)
		}
		if strings.Contains(t, s.p.Marker[0]) || strings.Contains(t, s.p.Marker[1]) {
			return "", pyvalue.ValueError("the atom %s holds %s%s, which the %s glue reserves for its markers", pyvalue.StrRepr(t), s.p.Marker[0], s.p.Marker[1], s.language)
		}
		return s.enclosed(s.p.Atom, t)
	}
	return s.marker(form)
}

// atom is text in the atom brackets, which it may hold balanced or
// escaped.
func (s *spelling) atom(text string) (string, error) {
	opening, closing := s.p.Atom[0], s.p.Atom[1]
	depth := 0
	for _, t := range s.scan([]rune(text)) {
		switch t {
		case opening:
			depth++
		case closing:
			depth--
			if depth < 0 {
				return "", pyvalue.ValueError("the atom %s holds %s unopened, which closes what the %s glue encloses in %s %s: escape it as %s%s", pyvalue.StrRepr(text), closing, s.language, opening, closing, escape, closing)
			}
		}
	}
	if depth > 0 {
		return "", pyvalue.ValueError("the atom %s holds %s unclosed: escape it as %s%s", pyvalue.StrRepr(text), opening, escape, opening)
	}
	if strings.HasSuffix(text, escape) {
		return "", pyvalue.ValueError("the atom %s ends in a backslash, which would escape the %s closing it", pyvalue.StrRepr(text), closing)
	}
	return opening + text + closing, nil
}

func (s *spelling) name(name string) (string, error) {
	for _, t := range s.brackets {
		if strings.Contains(name, t) {
			return "", pyvalue.ValueError("the name %s holds %s: a name of the %s glue holds no bracket", pyvalue.StrRepr(name), t, s.language)
		}
	}
	return s.p.Name[0] + name + s.p.Name[1], nil
}

func (s *spelling) enclosed(pair [2]string, text string) (string, error) {
	if strings.Contains(text, pair[1]) {
		return "", pyvalue.ValueError("%s holds %s, which closes what the %s glue encloses in %s%s", pyvalue.StrRepr(text), pair[1], s.language, pair[0], pair[1])
	}
	return pair[0] + text + pair[1], nil
}

func (s *spelling) marker(form any) (string, error) {
	name, _, _ := pyvalue.OnlyKey(form)
	c, ok := s.construct(string(name))
	if ok && c.Term {
		return "", pyvalue.ValueError("the construct %s is a TERM, which does not stand as a conjunct", name)
	}
	if !ok {
		var names []string
		for _, c := range s.constructs {
			if !c.Term {
				names = append(names, c.Name)
			}
		}
		return "", pyvalue.ValueError("no construct %s; the constructs are %s", pyvalue.StrRepr(string(name)), strings.Join(names, ", "))
	}
	arguments, _ := pyvalue.Item(form, string(name))
	t, err := s.phrase(c, arguments, form)
	return s.p.Marker[0] + t + s.p.Marker[1], err
}

// phrase is the phrase of the template of c over arguments, those of form.
func (s *spelling) phrase(c construct, arguments, form any) (string, error) {
	var args []any
	if c.Fields == nil {
		l, err := pyvalue.ArgList(arguments)
		if err != nil {
			return "", err
		}
		args = l
	} else {
		obj, ok := arguments.(*pyvalue.Object)
		if !ok {
			_, err := pyvalue.Item(arguments, c.Fields[0])
			return "", err
		}
		var err error
		if args, err = c.Arguments(obj.Get); err != nil {
			return "", pyvalue.ValueError("%s", err.Error())
		}
	}
	shapes, ok := c.shapesOf(len(args))
	if !ok {
		return "", pyvalue.ValueError("the construct %s takes no %d arguments: %s", c.Name, len(args), pyvalue.Repr(form))
	}
	written := make([]string, len(args))
	for k, a := range args {
		w, err := s.arg(c, shapes[k], a)
		if err != nil {
			return "", err
		}
		written[k] = w
	}
	joiner := s.p.Separator
	if c.Rest == argString {
		joiner = s.p.Alternative
	}
	tokens := c.tokens
	if c.Fields != nil && len(args) < len(c.Shapes) {
		tokens = c.omitted
	}
	var b strings.Builder
	for _, t := range tokens {
		switch {
		case t.isText():
			b.WriteString(t.text)
		case t.arg == restToken:
			b.WriteString(strings.Join(written[len(c.Shapes):], joiner))
		default:
			b.WriteString(written[t.arg])
		}
	}
	return b.String(), nil
}

// scalar says whether v is a literal marker version 2 spells.
func scalar(v any) bool {
	switch v.(type) {
	case nil, bool, pyvalue.Int, float64, string:
		return true
	}
	return false
}

func (s *spelling) arg(c construct, shape string, arg any) (string, error) {
	switch shape {
	case argTerm:
		kind, _, err := pyvalue.OnlyKey(arg)
		if err != nil {
			return "", err
		}
		v, _ := pyvalue.Item(arg, string(kind))
		switch kind {
		case forms.Arg:
			return hole(v)
		case forms.Value:
			if !scalar(v) {
				return "", pyvalue.ValueError("the %s glue writes a literal of the construct %s as a number, a string, a truth value or null, not %s: marker version %s spells no tuple, set or map", s.language, c.Name, pyvalue.Repr(v), s.version)
			}
			return pyvalue.Dumps(v), nil
		case forms.Index, forms.Field:
			ic, _ := s.construct(string(kind))
			return s.phrase(ic, v, arg)
		case forms.Term:
			t, err := joined(v)
			if err != nil {
				return "", err
			}
			return "", pyvalue.ValueError("the %s glue writes an argument of the construct %s as a hole or a literal, not the term %s: a natural language has no expressions", s.language, c.Name, pyvalue.StrRepr(t))
		}
		return "", pyvalue.ValueError("a term is an arg, a value, an index, a field or a term, not %s", pyvalue.Repr(arg))
	case argString:
		name, ok := arg.(string)
		if !ok {
			return "", pyvalue.ValueError("%s is not a name", pyvalue.Repr(arg))
		}
		if s.nests {
			return s.name(name)
		}
		return s.enclosed(s.p.Name, name)
	case argHole:
		return hole(arg)
	case argHoles:
		return s.holes(arg)
	case argPairs:
		pairs, err := pyvalue.ArgList(arg)
		if err != nil {
			return "", err
		}
		parts := make([]string, len(pairs))
		for k, p := range pairs {
			if parts[k], err = s.holes(p); err != nil {
				return "", err
			}
		}
		return s.list(parts), nil
	case argBindings:
		if s.p.Binding == "" {
			return "", pyvalue.ValueError("marker version %s of the %s glue spells no binding", s.version, s.language)
		}
		bindings, err := pyvalue.ArgList(arg)
		if err != nil {
			return "", err
		}
		parts := make([]string, len(bindings))
		for k, b := range bindings {
			var w strings.Builder
			for _, t := range tokensOf(s.p.Binding) {
				switch {
				case t.isText():
					w.WriteString(t.text)
				case t.arg == 0:
					h, err := pyvalue.Item(b, "hole")
					if err != nil {
						return "", err
					}
					x, err := hole(h)
					if err != nil {
						return "", err
					}
					w.WriteString(x)
				default:
					term, err := pyvalue.Item(b, "term")
					if err != nil {
						return "", err
					}
					x, err := s.arg(c, argTerm, term)
					if err != nil {
						return "", err
					}
					w.WriteString(x)
				}
			}
			parts[k] = w.String()
		}
		return strings.Join(parts, s.p.Separator), nil
	}
	return s.item(arg)
}

func (s *spelling) holes(arg any) (string, error) {
	hs, err := pyvalue.ArgList(arg)
	if err != nil {
		return "", err
	}
	parts := make([]string, len(hs))
	for k, h := range hs {
		if parts[k], err = hole(h); err != nil {
			return "", err
		}
	}
	return s.list(parts), nil
}

func (s *spelling) list(items []string) string {
	return s.p.List[0] + strings.Join(items, s.p.Separator) + s.p.List[1]
}

// hole is the hole reading the argument i.
func hole(i any) (string, error) {
	n, ok := i.(pyvalue.Int)
	if !ok || n.N.Sign() < 0 {
		return "", pyvalue.ValueError("%s is not the index of an argument", pyvalue.Repr(i))
	}
	return string(holeOpen) + n.N.String() + string(holeClose), nil
}

// joined is the text of atom, each hole written as the glue parses it.
func joined(atom any) (string, error) {
	text, err := pyvalue.Item(atom, "text")
	if err != nil {
		return "", err
	}
	holes, err := pyvalue.Item(atom, "holes")
	if err != nil {
		return "", err
	}
	nt, err := pyvalue.Length(text)
	if err != nil {
		return "", err
	}
	nh, err := pyvalue.Length(holes)
	if err != nil {
		return "", err
	}
	if nt != nh+1 {
		return "", pyvalue.ValueError("an atom has one piece of text more than it has holes, not %d pieces for %d holes", nt, nh)
	}
	pieces, _ := pyvalue.Items(text)
	for _, t := range pieces {
		in, err := contains(t, string(holeOpen))
		if err != nil {
			return "", err
		}
		if !in {
			if in, err = contains(t, string(holeClose)); err != nil {
				return "", err
			}
		}
		if in {
			return "", pyvalue.ValueError("an atom of a natural-language glue may not hold the characters U+E000 and U+E001, which stand for its holes")
		}
	}
	first, ok := pieces[0].(string)
	if !ok {
		return "", pyvalue.TypeError("unsupported operand type(s) for +: '%s' and 'str'", pyvalue.TypeName(pieces[0]))
	}
	hs, err := pyvalue.Items(holes)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(first)
	for k, h := range hs {
		x, err := hole(h)
		if err != nil {
			return "", err
		}
		t, err := pyvalue.Add(x, pieces[k+1], "+")
		if err != nil {
			return "", err
		}
		b.WriteString(t.(string))
	}
	return b.String(), nil
}

// contains is sub in v, as Python's in reads it.
func contains(v any, sub string) (bool, error) {
	switch v := v.(type) {
	case string:
		return strings.Contains(v, sub), nil
	case pyvalue.List:
		for _, x := range v {
			if pyvalue.Equal(x, sub) {
				return true, nil
			}
		}
		return false, nil
	case *pyvalue.Object:
		_, ok := v.Get(sub)
		return ok, nil
	}
	return false, pyvalue.TypeError("argument of type '%s' is not a container or iterable", pyvalue.TypeName(v))
}

// split is source as its pieces of text and the holes between them.
func split(source string) (pyvalue.List, pyvalue.List) {
	text, holes := pyvalue.List{}, pyvalue.List{}
	at := 0
	for _, m := range holePattern.FindAllStringSubmatchIndex(source, -1) {
		text = append(text, source[at:m[0]])
		n, _ := strconv.Atoi(source[m[2]:m[3]])
		holes = append(holes, pyvalue.IntOf(n))
		at = m[1]
	}
	return append(text, source[at:]), holes
}
