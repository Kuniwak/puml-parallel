package csdf

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
)

// EscapedToolPrefix is the escape of @ in an atom, which a later major
// release reads as text (docs/NO_BUILTIN_SYNTAX.md, Migration and
// versioning).
const EscapedToolPrefix = `\@`

// DeprecatedUse is a use of the tools' own clause syntax on Line: a
// builtin or ∃ (Construct "@eq", "@exists", …) or the escape \@.
type DeprecatedUse struct {
	Line      int
	Construct string
}

// DeprecatedUses are the uses of the tools' own clause syntax in every
// clause of tree, in the order they are written.
func DeprecatedUses(tree *SyntaxTree) []DeprecatedUse {
	var uses []DeprecatedUse
	for _, c := range Clauses(tree.Body) {
		uses = append(uses, ClauseDeprecatedUses(c.Clause)...)
	}
	return uses
}

// ClauseDeprecatedUses are the uses of the tools' own syntax in the clause
// c: its escapes \@ first, then its builtins and ∃ as they nest.
func ClauseDeprecatedUses(c *ClauseSyntax) []DeprecatedUse {
	var uses []DeprecatedUse
	if HoldsEscapedToolPrefix(c.Text) {
		uses = append(uses, DeprecatedUse{Line: c.Line, Construct: EscapedToolPrefix})
	}
	var walk func(s clause.Syntax)
	walk = func(s clause.Syntax) {
		for _, k := range s.Conjuncts {
			switch k := k.(type) {
			case *clause.SynExists:
				uses = append(uses, DeprecatedUse{Line: c.Line, Construct: "@exists"})
				walk(k.Body)
			case *clause.SynBuiltin:
				uses = append(uses, DeprecatedUse{Line: c.Line, Construct: "@" + string(k.Op)})
			}
		}
	}
	walk(c.Syntax)
	return uses
}

// HoldsEscapedToolPrefix says whether the clause text holds the escape \@,
// a backslash itself escaped not starting one.
func HoldsEscapedToolPrefix(text string) bool {
	rs := []rune(text)
	for i := 0; i+1 < len(rs); i++ {
		if rs[i] != '\\' {
			continue
		}
		if rs[i+1] == '@' {
			return true
		}
		if rs[i+1] == '\\' {
			i++
		}
	}
	return false
}

// WrittenClause is a clause as written and whether it is a post, not a
// guard.
type WrittenClause struct {
	Clause *ClauseSyntax
	Post   bool
}

// Clauses are the clauses written in body, its states' and notes' bodies
// included, in the order they are written.
func Clauses(body []Element) []WrittenClause {
	var out []WrittenClause
	add := func(post bool, c *ClauseSyntax) {
		if c != nil {
			out = append(out, WrittenClause{Clause: c, Post: post})
		}
	}
	for _, e := range body {
		switch e := e.(type) {
		case *StartEdgeSyntax:
			add(true, e.Post)
		case *EdgeSyntax:
			add(false, e.Guard)
			add(true, e.Post)
		case *EndEdgeSyntax:
			add(false, e.Guard)
		case *SyncSyntax:
			add(false, e.Guard)
		case *ConstrainSyntax:
			add(false, e.Guard)
		case *StateSyntax:
			out = append(out, Clauses(e.Body)...)
		case *NoteSyntax:
			out = append(out, Clauses(e.Lines)...)
		}
	}
	return out
}

// DeprecationWarner writes a warning of each use of the tools' own clause
// syntax, once per construct, to its writer.
type DeprecationWarner struct {
	mu   sync.Mutex
	w    io.Writer
	seen map[string]bool
}

// NewDeprecationWarner is a warner writing to w, having warned of nothing.
func NewDeprecationWarner(w io.Writer) *DeprecationWarner {
	return &DeprecationWarner{w: w, seen: map[string]bool{}}
}

// Warn writes a warning of each of uses, in the file path ("" when it is
// not known), whose construct it has not warned of yet.
func (dw *DeprecationWarner) Warn(path string, uses []DeprecatedUse) {
	dw.mu.Lock()
	defer dw.mu.Unlock()
	for _, u := range uses {
		if dw.seen[u.Construct] {
			continue
		}
		dw.seen[u.Construct] = true
		fmt.Fprintf(dw.w, "Warning: %s: %s\n", where(path, u.Line), deprecationOf(u.Construct))
	}
}

func where(path string, line int) string {
	if path == "" {
		return fmt.Sprintf("line %d", line)
	}
	return fmt.Sprintf("%s:%d", path, line)
}

func deprecationOf(construct string) string {
	if construct == EscapedToolPrefix {
		return `the escape \@ is deprecated, and a later major release reads it as the text \@: write @ unescaped where it does not start a conjunct, as csdflint -rewrite does (docs/NO_BUILTIN_SYNTAX.md)`
	}
	return fmt.Sprintf("%s is deprecated, and a later major release refuses it: write the construct %s as the marker a glue spells for it, as csdflint -rewrite with that glue does (docs/NO_BUILTIN_SYNTAX.md)", construct, strings.TrimPrefix(construct, "@"))
}

var deprecations atomic.Pointer[DeprecationWarner]

func init() { deprecations.Store(NewDeprecationWarner(io.Discard)) }

// WarnDeprecationsWith makes dw warn of the uses of the tools' own clause
// syntax in every diagram Parse reads from now on, until restore is
// called; a tool's run installs one writing to its standard error.
func WarnDeprecationsWith(dw *DeprecationWarner) (restore func()) {
	old := deprecations.Swap(dw)
	return func() { deprecations.Store(old) }
}

// WarnDeprecated warns, as Parse would, of the uses of the tools' own
// clause syntax in source, read from path; a source that is no diagram
// warns of nothing. A tool calls it where it reads a file, which Parse is
// later given without the path.
func WarnDeprecated(path, source string) {
	tree, err := newSourceParser(source).parse()
	if err != nil {
		return
	}
	deprecations.Load().Warn(path, DeprecatedUses(tree))
}
