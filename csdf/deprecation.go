package csdf

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v13/csdf/clause"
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
		if rs[i+1] == '@' && !startsConjunct(string(rs[:i])) {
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

// startsConjunct says whether what follows the clause text before starts a
// conjunct: there the grammar of this release needs \@, which is no
// deprecation, since it cannot be written otherwise yet.
func startsConjunct(before string) bool {
	b := strings.TrimRight(before, " ")
	return b == "" || strings.HasSuffix(b, "∧") || strings.HasSuffix(b, ") (")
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
			add(true, e.Post())
		case *EdgeSyntax:
			add(false, e.Guard())
			add(true, e.Post())
		case *EndEdgeSyntax:
			add(false, e.Guard())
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

// Deprecation is a deprecated way of writing, What, what a later major
// release does with it, Later, and what to do instead, Do.
type Deprecation struct {
	What, Later, Do string
}

// String is the one form every deprecation is told in.
func (d Deprecation) String() string {
	return fmt.Sprintf("%s is deprecated; a later major release %s: %s (docs/NO_BUILTIN_SYNTAX.md)", d.What, d.Later, d.Do)
}

// DeprecationOf is the deprecation of the construct of a DeprecatedUse.
func DeprecationOf(construct string) Deprecation {
	if construct == EscapedToolPrefix {
		return Deprecation{What: `the escape \@`, Later: `reads it as the text \@`, Do: "write @ unescaped where it does not start a conjunct, as csdflint -rewrite does"}
	}
	return Deprecation{What: construct, Later: "refuses it", Do: fmt.Sprintf("write the construct %s as the marker a glue spells for it, as csdflint -rewrite with that glue does", strings.TrimPrefix(construct, "@"))}
}

// Warner says a warning once per key; *cli.Warner is one.
type Warner interface {
	Warn(key, message string)
}

// WarnDeprecated says, through w, the deprecation of each use of the tools'
// own clause syntax in the diagram source read from the file name ("-" for
// standard input), once per construct, at name:line; a source that is no
// diagram says nothing.
func WarnDeprecated(w Warner, name, source string) {
	tree, err := Parse(name, source)
	if err != nil {
		return
	}
	for _, u := range DeprecatedUses(tree) {
		w.Warn(u.Construct, fmt.Sprintf("%s:%d: %s", name, u.Line, DeprecationOf(u.Construct)))
	}
}
