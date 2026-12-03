package csdf

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// EscapedToolPrefix is the escape of @ in an atom in the grammar of step 2
// (docs/NO_BUILTIN_SYNTAX.md, Migration and versioning), which the
// grammar of this release reads as the text \@.
const EscapedToolPrefix = `\@`

// Step2Use is a use of the grammar of step 2 (ParseStep2) on Line, which
// csdflint -rewrite rewrites: a builtin or ∃ (Construct "@eq", "@exists",
// …) or the escape \@.
type Step2Use struct {
	Line      int
	Construct string
}

// Step2Uses are the uses of the grammar of step 2 in every clause of tree,
// a tree ParseStep2 read, in the order they are written.
func Step2Uses(tree *SyntaxTree) []Step2Use {
	var uses []Step2Use
	for _, c := range Clauses(tree.Body) {
		uses = append(uses, ClauseStep2Uses(c.Clause)...)
	}
	return uses
}

// ClauseStep2Uses are the uses of the grammar of step 2 in the clause c:
// its escapes \@ first, then its builtins and ∃ as they nest.
func ClauseStep2Uses(c *ClauseSyntax) []Step2Use {
	var uses []Step2Use
	if HoldsEscapedToolPrefix(c.Text) {
		uses = append(uses, Step2Use{Line: c.Line, Construct: EscapedToolPrefix})
	}
	var walk func(s clause.Syntax)
	walk = func(s clause.Syntax) {
		for _, k := range s.Conjuncts {
			switch k := k.(type) {
			case *clause.SynExists:
				uses = append(uses, Step2Use{Line: c.Line, Construct: "@exists"})
				walk(k.Body)
			case *clause.SynBuiltin:
				uses = append(uses, Step2Use{Line: c.Line, Construct: "@" + string(k.Op)})
			}
		}
	}
	walk(c.Syntax)
	return uses
}

// HoldsEscapedToolPrefix says whether the clause text holds the escape \@
// of the grammar of step 2, a backslash itself escaped not starting one.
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
