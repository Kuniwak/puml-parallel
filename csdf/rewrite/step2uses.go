package rewrite

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
)

// escapedToolPrefix is the escape of @ in an atom in the grammar of step 2
// (docs/NO_BUILTIN_SYNTAX.md, Migration and versioning), which the
// grammar of this release reads as the text \@.
const escapedToolPrefix = `\@`

// step2Use is a use of the grammar of step 2 (csdf.ParseStep2) on Line, which
// csdflint -rewrite rewrites: a builtin or ∃ (Construct "@eq", "@exists",
// …) or the escape \@.
type step2Use struct {
	Line      int
	Construct string
}

// step2Uses are the uses of the grammar of step 2 in every clause of tree,
// a tree csdf.ParseStep2 read, in the order they are written.
func step2Uses(tree *csdf.SyntaxTree) []step2Use {
	var uses []step2Use
	for _, c := range clauses(tree.Body) {
		uses = append(uses, clauseStep2Uses(c.Clause)...)
	}
	return uses
}

// clauseStep2Uses are the uses of the grammar of step 2 in the clause c:
// its escapes \@ first, then its builtins and ∃ as they nest.
func clauseStep2Uses(c *csdf.ClauseSyntax) []step2Use {
	var uses []step2Use
	if holdsEscapedToolPrefix(c.Text) {
		uses = append(uses, step2Use{Line: c.Line, Construct: escapedToolPrefix})
	}
	var walk func(s clause.Syntax)
	walk = func(s clause.Syntax) {
		for _, k := range s.Conjuncts {
			switch k := k.(type) {
			case *clause.SynExists:
				uses = append(uses, step2Use{Line: c.Line, Construct: "@exists"})
				walk(k.Body)
			case *clause.SynBuiltin:
				uses = append(uses, step2Use{Line: c.Line, Construct: "@" + string(k.Op)})
			}
		}
	}
	walk(c.Syntax)
	return uses
}

// holdsEscapedToolPrefix says whether the clause text holds the escape \@
// of the grammar of step 2, a backslash itself escaped not starting one.
func holdsEscapedToolPrefix(text string) bool {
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

// writtenClause is a clause as written and whether it is a post, not a
// guard, and of a post the state its edge leads to.
type writtenClause struct {
	Clause *csdf.ClauseSyntax
	Post   bool
	Dst    string
	// Where is where the clause is written, which tells how PlantUML
	// draws it (creole.Where).
	Where creole.Where
}

// clauses are the clauses written in body, its states' and notes' bodies
// included, in the order they are written.
func clauses(body []csdf.Element) []writtenClause {
	var out []writtenClause
	add := func(post bool, c *csdf.ClauseSyntax, dst string, where creole.Where) {
		if c != nil {
			out = append(out, writtenClause{Clause: c, Post: post, Dst: dst, Where: where})
		}
	}
	for _, e := range body {
		switch e := e.(type) {
		case *csdf.StartEdgeSyntax:
			add(true, e.Post(), e.Dst, creole.EdgeLabel)
		case *csdf.EdgeSyntax:
			add(false, e.Guard(), "", creole.InLabel)
			add(true, e.Post(), e.Dst, creole.InLabel)
		case *csdf.EndEdgeSyntax:
			add(false, e.Guard(), "", creole.EdgeLabel)
		case *csdf.SyncSyntax:
			add(false, e.Guard(), "", creole.InNoteLine)
		case *csdf.ConstrainSyntax:
			add(false, e.Guard(), "", creole.InNoteLine)
		case *csdf.StateSyntax:
			out = append(out, clauses(e.Body)...)
		case *csdf.NoteSyntax:
			out = append(out, clauses(e.Lines)...)
		}
	}
	return out
}
