package cspm

import (
	"strings"
	"unicode"
)

// tokenKind is what a token is: a name, a symbol, or the end of the source.
type tokenKind int

const (
	tokenEOF tokenKind = iota
	tokenIdent
	tokenSymbol
)

// token is a token of the source, where it starts.
type token struct {
	Pos
	kind tokenKind
	text string
}

// symbols are the symbols of the fragment, the longer before any it starts
// with, so that the first that matches is the longest.
var symbols = []string{
	"[FD=", "[T=", "[F=",
	"|||", "|~|",
	"[[", "]]", "[]", "[|", "|]", "||", "{|", "|}", "->", "<-",
	"[", "]", "{", "}", "(", ")", ",", "=", ";", "\\",
}

// lex splits source into its tokens, comments ("-- ..." to the end of the
// line, "{- ... -}") and whitespace left out, the last token tokenEOF.
func lex(source string) ([]token, error) {
	l := &lexer{src: []rune(source), pos: Pos{Line: 1, Col: 1}}
	var toks []token
	for {
		if err := l.skipTrivia(); err != nil {
			return nil, err
		}
		if l.i >= len(l.src) {
			return append(toks, token{Pos: l.pos, kind: tokenEOF}), nil
		}
		t, err := l.next()
		if err != nil {
			return nil, err
		}
		toks = append(toks, t)
	}
}

type lexer struct {
	src []rune
	i   int
	pos Pos
}

func (l *lexer) hasPrefix(s string) bool {
	return strings.HasPrefix(string(l.src[l.i:min(len(l.src), l.i+len([]rune(s)))]), s)
}

func (l *lexer) advance(n int) {
	for range n {
		if l.src[l.i] == '\n' {
			l.pos = Pos{Line: l.pos.Line + 1, Col: 1}
		} else {
			l.pos.Col++
		}
		l.i++
	}
}

func (l *lexer) skipTrivia() error {
	for l.i < len(l.src) {
		switch {
		case unicode.IsSpace(l.src[l.i]):
			l.advance(1)
		case l.hasPrefix("--"):
			for l.i < len(l.src) && l.src[l.i] != '\n' {
				l.advance(1)
			}
		case l.hasPrefix("{-"):
			start := l.pos
			l.advance(2)
			for !l.hasPrefix("-}") {
				if l.i >= len(l.src) {
					return errorAt(start, "a comment is not closed by -}, the one opened")
				}
				l.advance(1)
			}
			l.advance(2)
		default:
			return nil
		}
	}
	return nil
}

func (l *lexer) next() (token, error) {
	start := l.pos
	if r := l.src[l.i]; unicode.IsLetter(r) {
		j := l.i
		for j < len(l.src) && (unicode.IsLetter(l.src[j]) || unicode.IsDigit(l.src[j]) || l.src[j] == '_') {
			j++
		}
		for j < len(l.src) && l.src[j] == '\'' {
			j++
		}
		text := string(l.src[l.i:j])
		l.advance(j - l.i)
		return token{Pos: start, kind: tokenIdent, text: text}, nil
	}
	for _, s := range symbols {
		if l.hasPrefix(s) {
			l.advance(len([]rune(s)))
			return token{Pos: start, kind: tokenSymbol, text: s}, nil
		}
	}
	return token{}, errorAt(start, "%q is not in the fragment of CSPm without data (docs/CSPM.md), as written", l.src[l.i])
}
