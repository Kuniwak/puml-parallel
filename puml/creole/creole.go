// Package creole reads, and writes, the inline markup of PlantUML's Creole that a label
// of a state diagram may hold: line breaks (\n, \l, \r), the tags <b>, <i>,
// <u>, <s>, <color:…>, <size:…> and <back:…>, the wiki markers **, //, "",
// __, -- and ~~, links ([[target label]]), decimal character references (&#126;), and the escape ~ before one of the characters PlantUML escapes
// (escapable). What is not markup is text, so a label that holds none reads
// as written.
package creole

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Align is how a line is aligned in its block.
type Align string

const (
	Left   Align = "left"
	Center Align = "center"
	Right  Align = "right"
)

// Style is how a span is drawn. The zero value is the plain text of the
// block; Size 0 is the size of the block.
type Style struct {
	Bold      bool    `json:"bold,omitempty"`
	Italic    bool    `json:"italic,omitempty"`
	Underline bool    `json:"underline,omitempty"`
	Strike    bool    `json:"strike,omitempty"`
	Wave      bool    `json:"wave,omitempty"`
	Mono      bool    `json:"mono,omitempty"`
	Color     string  `json:"color,omitempty"`
	Back      string  `json:"back,omitempty"`
	Size      float64 `json:"size,omitempty"`
}

// Span is a run of text in one style.
type Span struct {
	Text  string `json:"text"`
	Style Style  `json:"style"`
}

// Line is a line of a block: its alignment, told by the break that ends it,
// and its spans.
type Line struct {
	Align Align
	Spans []Span
}

var (
	colourValue = regexp.MustCompile(`^(#[0-9A-Fa-f]{3,8}|[A-Za-z]+)$`)
	sizeValue   = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	// link is a link, "[[target{tooltip} label]]", which PlantUML draws as
	// its label, or as its target when it has none, the label read as
	// text: a target of no space or bracket, a tooltip, and a label
	// starting with no space, the spaces after the [[ and before the ]]
	// left out.
	link = regexp.MustCompile(`^\[\[\s*([^\s\[\]{}]+)(?:\{[^{}]*\})?(?: ([^\s\[\]][^\[\]]*?))?\s*\]\]`)
	// decimalReference is a decimal character reference.
	decimalReference = regexp.MustCompile(`^&#([0-9]{1,7});`)
)

// markers are the wiki markers, each with the style it toggles.
var markers = []struct {
	mark  string
	apply func(*Style)
}{
	{"**", func(s *Style) { s.Bold = !s.Bold }},
	{"//", func(s *Style) { s.Italic = !s.Italic }},
	{`""`, func(s *Style) { s.Mono = !s.Mono }},
	{"__", func(s *Style) { s.Underline = !s.Underline }},
	{"--", func(s *Style) { s.Strike = !s.Strike }},
	{"~~", func(s *Style) { s.Wave = !s.Wave }},
}

// linkColour is the colour PlantUML draws a link in.
const linkColour = "#00F"

// escapable are the characters a ~ makes text of. PlantUML draws a ~
// before any other character as written, so ~~ is two tildes and the
// internal choice |~| is drawn as itself.
const escapable = "\"#*-./<[]_"

// frame is an open tag: its name and the style before it.
type frame struct {
	name  string
	saved Style
}

// parser reads one text into lines.
type parser struct {
	lines []Line
	spans []Span
	text  strings.Builder
	style Style
	open  []frame
	// marks are the wiki markers toggled on the current line.
	marks map[string]bool
}

// Parse reads s into its lines. A break that ends s leaves no empty line
// after it.
func Parse(s string) []Line {
	p := &parser{marks: map[string]bool{}}
	for i := 0; i < len(s); {
		i = p.step(s, i)
	}
	if p.text.Len() > 0 || len(p.spans) > 0 {
		p.breakLine(Center)
	}
	return p.lines
}

// step reads the markup or the character at i and answers where to go on.
func (p *parser) step(s string, i int) int {
	rest := s[i:]
	switch {
	case strings.HasPrefix(rest, `\n`):
		p.breakLine(Center)
		return i + 2
	case strings.HasPrefix(rest, `\l`):
		p.breakLine(Left)
		return i + 2
	case strings.HasPrefix(rest, `\r`):
		p.breakLine(Right)
		return i + 2
	case strings.HasPrefix(rest, `\~`):
		p.text.WriteByte('~')
		return i + 2
	case len(rest) > 1 && rest[0] == '~' && strings.IndexByte(escapable, rest[1]) >= 0:
		p.text.WriteByte(rest[1])
		return i + 2
	case strings.HasPrefix(rest, "[["):
		if m := link.FindStringSubmatch(rest); m != nil {
			p.flush()
			text := m[2]
			if text == "" {
				text = m[1]
			}
			style := p.style
			style.Color, style.Underline = linkColour, true
			p.spans = append(p.spans, Span{Text: text, Style: style})
			return i + len(m[0])
		}
	case strings.HasPrefix(rest, "&#"):
		if r, n := reference(rest); n > 0 {
			p.text.WriteRune(r)
			return i + n
		}
	case strings.HasPrefix(rest, "<"):
		if n := p.tag(rest); n > 0 {
			return i + n
		}
	}
	for _, m := range markers {
		if !strings.HasPrefix(rest, m.mark) {
			continue
		}
		if p.marks[m.mark] || closedOnLine(rest[len(m.mark):], m.mark) {
			p.flush()
			p.marks[m.mark] = !p.marks[m.mark]
			m.apply(&p.style)
			return i + len(m.mark)
		}
	}
	r, size := firstRune(rest)
	p.text.WriteString(r)
	return i + size
}

// closedOnLine tells whether mark is written again in rest before the line
// ends, after one character at least: PlantUML reads a pair of marks with
// nothing between as text.
func closedOnLine(rest, mark string) bool {
	end := len(rest)
	for _, br := range []string{`\n`, `\l`, `\r`} {
		if j := strings.Index(rest, br); j >= 0 && j < end {
			end = j
		}
	}
	if end == 0 {
		return false
	}
	_, size := firstRune(rest)
	return size <= end && strings.Contains(rest[size:end], mark)
}

// reference reads the decimal character reference "&#NNN;" rest starts
// with and answers its character and length, or a length 0 when rest starts
// with none: PlantUML reads no other reference.
func reference(rest string) (rune, int) {
	m := decimalReference.FindStringSubmatch(rest)
	if m == nil {
		return 0, 0
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || !utf8.ValidRune(rune(n)) || n > utf8.MaxRune {
		return 0, 0
	}
	return rune(n), len(m[0])
}

func firstRune(s string) (string, int) {
	for _, r := range s {
		n := len(string(r))
		return s[:n], n
	}
	return "", 0
}

// tag reads the tag rest starts with and answers its length, or 0 when rest
// starts with no tag this package knows.
func (p *parser) tag(rest string) int {
	end := strings.IndexByte(rest, '>')
	if end < 0 {
		return 0
	}
	body := rest[1:end]
	if strings.HasPrefix(body, "/") {
		return p.closeTag(body[1:], end+1)
	}
	name, value, hasValue := strings.Cut(body, ":")
	next := p.style
	switch {
	case !hasValue && (name == "b"):
		next.Bold = true
	case !hasValue && (name == "i"):
		next.Italic = true
	case !hasValue && (name == "u"):
		next.Underline = true
	case !hasValue && (name == "s" || name == "strike" || name == "del"):
		next.Strike = true
		name = "s"
	case hasValue && name == "color" && colourValue.MatchString(value):
		next.Color = value
	case hasValue && name == "back" && colourValue.MatchString(value):
		next.Back = value
	case hasValue && name == "size" && sizeValue.MatchString(value):
		next.Size, _ = strconv.ParseFloat(value, 64)
	default:
		return 0
	}
	p.flush()
	p.open = append(p.open, frame{name: name, saved: p.style})
	p.style = next
	return end + 1
}

// closeTag closes the innermost open tag named name and answers n, or 0
// when none is open.
func (p *parser) closeTag(name string, n int) int {
	if name == "strike" || name == "del" {
		name = "s"
	}
	for j := len(p.open) - 1; j >= 0; j-- {
		if p.open[j].name != name {
			continue
		}
		p.flush()
		p.style = p.open[j].saved
		p.open = p.open[:j]
		return n
	}
	return 0
}

// flush ends the span being read.
func (p *parser) flush() {
	if p.text.Len() == 0 {
		return
	}
	p.spans = append(p.spans, Span{Text: p.text.String(), Style: p.style})
	p.text.Reset()
}

// breakLine ends the line being read, aligned as align. A wiki marker does
// not go on across a break.
func (p *parser) breakLine(align Align) {
	p.flush()
	p.lines = append(p.lines, Line{Align: align, Spans: p.spans})
	p.spans = nil
	for _, m := range markers {
		if p.marks[m.mark] {
			m.apply(&p.style)
		}
	}
	p.marks = map[string]bool{}
}
