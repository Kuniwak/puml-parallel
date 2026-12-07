package creole

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Where is where a text is written in a diagram, which tells what of it
// PlantUML reads as markup.
type Where struct {
	// Breaks is whether \n, \l and \r break the line, as they do in a
	// label and not in a line of a note.
	Breaks bool
	// LineStart is whether the text starts a line, where a bullet, a
	// heading, a table or a separator may be.
	LineStart bool
	// Quoted is whether the text is written between quotes, as the name of
	// a state is, where \\ is a backslash and no " is.
	Quoted bool
	// Visibility is whether the text starts the label of an edge, whose
	// first ~, #, +, - or * PlantUML draws as the visibility of a member
	// of a class.
	Visibility bool
	// InState is whether the text is written in a line of a state, such as
	// a state variable, where PlantUML draws \~ as a ~ that escapes
	// nothing after it, unlike in a label: there \~ is refused.
	InState bool
}

var (
	// StateName is the name of a state, as written between its quotes.
	StateName = Where{Breaks: true, LineStart: true, Quoted: true}
	// EdgeLabel is the label of an edge, from its start.
	EdgeLabel = Where{Breaks: true, LineStart: true, Visibility: true}
	// LabelLine is a line of a label after a break, from its start.
	LabelLine = Where{Breaks: true, LineStart: true}
	// InLabel is a text inside a label past its start, such as a clause.
	InLabel = Where{Breaks: true}
	// StateLine is a line of a state, such as a state variable, from its
	// start.
	StateLine = Where{Breaks: true, LineStart: true, InState: true}
	// InStateLine is a text inside a line of a state past its start.
	InStateLine = Where{Breaks: true, InState: true}
	// NoteLine is a line of a note, from its start.
	NoteLine = Where{LineStart: true}
	// InNoteLine is a text inside a line of a note past its start.
	InNoteLine = Where{}
)

var (
	// lineMarkup is the markup PlantUML reads at the start of a line: a
	// bullet, a numbered item, a heading, an item of a tree, a table, and a
	// separator.
	lineMarkup = regexp.MustCompile(`^(?:[*#=]|\|_|\|.*\||<#|----|====|____|\.\.\.\.|(?:--|\.\.)\s.*\s(?:--|\.\.)$)`)
	// visibility is the visibility of a member of a class, which the label
	// of an edge may start with.
	visibility = regexp.MustCompile(`^[~#+\-*]`)
	// tagMarkup is a tag PlantUML reads, in any case: a style, a font, an
	// image, a code point, an icon, a sprite, or a stereotype.
	tagMarkup = regexp.MustCompile(`(?i)^<(?:/?(?:b|i|u|s|w|sub|sup|plain|strike|del|tt)>|(?:color|back|size|font|img|u|s|w)[:= ][^>]*>|/(?:color|back|size|font)>|U\+[0-9a-f]+>|[&$][^>\s]+>|<[^<>]*>>)`)
)

// MarkupError is a text holding markup, which PlantUML draws otherwise
// than as written.
type MarkupError struct {
	// Offset is the byte of the text the markup starts at.
	Offset int
	// Markup is the markup as written.
	Markup string
	// What is what PlantUML draws of it.
	What string
}

func (e *MarkupError) Error() string {
	return fmt.Sprintf("%q is %s to PlantUML, which does not draw it as written: write ~ before a mark, or &#N; for a character (docs/SYNTAX.md)", e.Markup, e.What)
}

// Plain is the text PlantUML draws of s, written at where, with no markup.
// PlantUML reads the backslashes of s first: where \n breaks a line, \\ is
// a backslash; then \t is a tab and \~ a ~. Then a ~ before one of the
// characters PlantUML escapes is that character, a decimal character
// reference is its character, and any markup is an error, as is a break.
func Plain(s string, where Where) (string, error) {
	if m := backslashError(s, where); m != nil {
		return "", m
	}
	drawn := backslashes(s, where)
	if m := lineMarkupOf(drawn, where); m != nil {
		return "", m
	}
	var b strings.Builder
	for i := 0; i < len(drawn); {
		rest := drawn[i:]
		if isEscape(rest) {
			b.WriteByte(rest[1])
			i += 2
			continue
		}
		if r, n := reference(rest); n > 0 {
			b.WriteRune(r)
			i += n
			continue
		}
		if m := markupAt(rest); m != nil {
			m.Offset = i
			return "", m
		}
		r, size := firstRune(rest)
		b.WriteString(r)
		i += size
	}
	return b.String(), nil
}

// backslashError is what PlantUML reads of s, written at where, otherwise
// than as characters of a line, or nil: where \n breaks a line, a break;
// and a " in the name of a state, which ends it. Whether a backslash at the
// end of a line continues it is the line's, which the reader of the line
// tells.
func backslashError(s string, where Where) *MarkupError {
	for i := 0; i < len(s); {
		rest := s[i:]
		switch {
		case where.Quoted && rest[0] == '"':
			return &MarkupError{Offset: i, Markup: `"`, What: "the end of the name"}
		case where.Breaks && strings.HasPrefix(rest, `\\`):
			i += 2
			continue
		case where.Breaks && isBreak(rest):
			return &MarkupError{Offset: i, Markup: rest[:2], What: "a line break"}
		case where.InState && strings.HasPrefix(rest, `\~`):
			return &MarkupError{Offset: i, Markup: `\~`, What: "a ~ escaping nothing in a line of a state, unlike in a label"}
		}
		i++
	}
	return nil
}

// backslashes is s, written at where, with the backslashes read as
// PlantUML reads them before any markup: where \n breaks a line, \\ is a
// backslash, the pairs read from the left; then \t is a tab and \~ a ~.
func backslashes(s string, where Where) string {
	if where.Breaks {
		s = strings.ReplaceAll(s, `\\`, `\`)
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, `\t`, "\t"), `\~`, "~")
}

// TrailingBackslashes is the number of backslashes PlantUML draws at the
// end of s, written at where.
func TrailingBackslashes(s string, where Where) int {
	drawn := backslashes(s, where)
	n := 0
	for len(drawn) > 0 {
		switch {
		case strings.HasSuffix(drawn, `\`):
			drawn = drawn[:len(drawn)-1]
		case strings.HasSuffix(drawn, "&#92;"):
			drawn = drawn[:len(drawn)-len("&#92;")]
		default:
			return n
		}
		n++
	}
	return n
}

// Escape is s written at where so that PlantUML draws it as s, and Plain
// reads it as s: each mark that would start markup is escaped, by ~ or by
// a decimal character reference, and so is a backslash that PlantUML would
// read with what follows it. Each mark is judged by what is written after
// it, so an escape written does not start markup with what is before it.
func Escape(s string, where Where) string {
	var tokens []string
	for i := 0; i < len(s); {
		r, size := firstRune(s[i:])
		tokens = append(tokens, r)
		i += size
	}
	pieces := make([]string, len(tokens))
	after := ""
	for i := len(tokens) - 1; i >= 0; i-- {
		t := tokens[i]
		rest := t + after
		switch {
		case where.Quoted && t == `"`:
			pieces[i] = "&#34;"
		case t == `\` && readsBackslash(after, where):
			pieces[i] = "&#92;"
		case t == `\`:
			pieces[i] = t
		case isEscape(rest):
			pieces[i] = "&#126;"
		case startsLine(tokens[:i]) && (lineMarkupOf(rest, where) != nil || where.LineStart && markupAt(rest) != nil):
			// A ~ at the start of a line may itself be markup.
			pieces[i] = referenceOf(t[0])
		case markupAt(rest) != nil:
			pieces[i] = escaped(t[0])
		default:
			if _, n := reference(rest); n > 0 {
				pieces[i] = "&#38;"
			} else {
				pieces[i] = t
			}
		}
		after = pieces[i] + after
	}
	return after
}

// startsLine tells whether a mark written after before starts the line:
// whether before is spaces alone, which PlantUML reads a line past.
func startsLine(before []string) bool {
	return strings.TrimLeft(strings.Join(before, ""), " \t") == ""
}

// readsBackslash tells whether PlantUML reads a backslash written before
// after, at where, with what follows it: at the end, before t or ~, and
// where \n breaks a line before a backslash or a break.
func readsBackslash(after string, where Where) bool {
	if after == "" {
		return true
	}
	if strings.IndexByte("t~", after[0]) >= 0 {
		return true
	}
	return where.Breaks && strings.IndexByte(`\nlr`, after[0]) >= 0
}

// lineMarkupOf is the markup the text s, written at where, starts with as
// a line, or nil.
func lineMarkupOf(s string, where Where) *MarkupError {
	// PlantUML reads a line from its first character that is no space.
	s = strings.TrimLeft(s, " \t")
	if where.Visibility {
		if m := visibility.FindString(s); m != "" {
			return &MarkupError{Markup: m, What: "the visibility of a member"}
		}
	}
	if where.LineStart {
		if m := lineMarkup.FindString(s); m != "" {
			return &MarkupError{Markup: m, What: "a bullet, a heading, a table or a separator"}
		}
	}
	return nil
}

// ReferenceLen is the length of the decimal character reference s starts
// with, which PlantUML draws as its character, or 0 when s starts with none.
func ReferenceLen(s string) int {
	_, n := reference(s)
	return n
}

// escaped is the mark c written inside a line so that it starts no markup:
// by ~ where PlantUML escapes c, which does not keep a < from starting a
// code point or a stereotype, and which a " in the name of a state, written
// &#34;, does not follow.
func escaped(c byte) string {
	if c != '<' && c != '"' && strings.IndexByte(escapable, c) >= 0 {
		return "~" + string(c)
	}
	return referenceOf(c)
}

// referenceOf is the decimal character reference of c, which PlantUML reads
// after any markup.
func referenceOf(c byte) string {
	return fmt.Sprintf("&#%d;", c)
}

// isBreak tells whether rest starts with a line break.
func isBreak(rest string) bool {
	return strings.HasPrefix(rest, `\n`) || strings.HasPrefix(rest, `\l`) || strings.HasPrefix(rest, `\r`)
}

// isEscape tells whether rest starts with ~ before a character PlantUML
// escapes.
func isEscape(rest string) bool {
	return len(rest) > 1 && rest[0] == '~' && strings.IndexByte(escapable, rest[1]) >= 0
}

// markupAt is the markup rest starts with, at offset 0, or nil: a link, a
// tag, or a wiki marker written again after it.
func markupAt(rest string) *MarkupError {
	if m := link.FindString(rest); m != "" {
		return &MarkupError{Markup: m, What: "a link"}
	}
	if strings.HasPrefix(rest, "[[") {
		return &MarkupError{Markup: "[[", What: "the start of a link"}
	}
	if m := tagMarkup.FindString(rest); m != "" {
		return &MarkupError{Markup: m, What: "a tag"}
	}
	for _, m := range markers {
		if !strings.HasPrefix(rest, m.mark) {
			continue
		}
		after := rest[len(m.mark):]
		if _, size := firstRune(after); size > 0 && strings.Contains(after[size:], m.mark) {
			return &MarkupError{Markup: m.mark, What: "a wiki marker of a style"}
		}
	}
	return nil
}

// Colour is text drawn in the colour c, written as the tag <color:c> that
// Parse reads: the one writer of that tag. Text is written as it is, so a
// caller escapes it first where it must read as written (Escape).
func Colour(c, text string) string {
	return "<color:" + c + ">" + text + "</color>"
}

// Size is text drawn at the size n, written as the tag <size:n> that Parse
// reads: the one writer of that tag. Text is written as it is, as Colour
// writes it.
func Size(n int, text string) string {
	return "<size:" + strconv.Itoa(n) + ">" + text + "</size>"
}
