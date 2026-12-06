package csdf

import "github.com/Kuniwak/puml-parallel/v14/puml/creole"

// WrittenClause is a clause as written and whether it is a post, not a
// guard, and of a post the state its edge leads to.
type WrittenClause struct {
	Clause *ClauseSyntax
	Post   bool
	Dst    string
	// Where is where the clause is written, which tells how PlantUML
	// draws it (creole.Where).
	Where creole.Where
}

// WrittenClauses are the clauses written in body, its states' and notes'
// bodies included, in the order they are written.
func WrittenClauses(body []Element) []WrittenClause {
	var out []WrittenClause
	add := func(post bool, c *ClauseSyntax, dst string, where creole.Where) {
		if c != nil {
			out = append(out, WrittenClause{Clause: c, Post: post, Dst: dst, Where: where})
		}
	}
	for _, e := range body {
		switch e := e.(type) {
		case *StartEdgeSyntax:
			add(true, e.Post(), e.Dst, creole.EdgeLabel)
		case *EdgeSyntax:
			add(false, e.Guard(), "", creole.InLabel)
			add(true, e.Post(), e.Dst, creole.InLabel)
		case *EndEdgeSyntax:
			add(false, e.Guard(), "", creole.EdgeLabel)
		case *SyncSyntax:
			add(false, e.Guard(), "", creole.InNoteLine)
		case *ConstrainSyntax:
			add(false, e.Guard(), "", creole.InNoteLine)
		case *StateSyntax:
			out = append(out, WrittenClauses(e.Body)...)
		case *NoteSyntax:
			out = append(out, WrittenClauses(e.Lines)...)
		}
	}
	return out
}
