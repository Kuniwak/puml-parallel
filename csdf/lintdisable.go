package csdf

// LintDisable is a CSDF-LINT-DISABLE line at Line: it disables Rule on the
// edge at EdgeLine, the line right after the run of CSDF-LINT-DISABLE lines
// it is in, for Reason; the start edge is an edge as any other. EdgeLine
// is 0 when that line is no edge (docs/NO_BUILTIN_SYNTAX.md, Lint suppression).
type LintDisable struct {
	Line     int
	Rule     string
	Reason   string
	EdgeLine int
}

// LintDisables is the CSDF-LINT-DISABLE lines of the body of tree, in
// source order, each bound to the edge written right after its run of
// consecutive CSDF-LINT-DISABLE lines, if any.
func LintDisables(tree *SyntaxTree) []LintDisable {
	var out []LintDisable
	for i, e := range tree.Body {
		l, ok := e.(*LintDisableSyntax)
		if !ok {
			continue
		}
		d := LintDisable{Line: l.Line, Rule: l.Rule, Reason: l.Reason}
		j, line := i+1, l.Line
		for j < len(tree.Body) {
			next, ok := tree.Body[j].(*LintDisableSyntax)
			if !ok || next.Line != line+1 {
				break
			}
			j, line = j+1, next.Line
		}
		if j < len(tree.Body) {
			switch edge := tree.Body[j].(type) {
			case *EdgeSyntax:
				if edge.Line == line+1 {
					d.EdgeLine = edge.Line
				}
			case *StartEdgeSyntax:
				if edge.Line == line+1 {
					d.EdgeLine = edge.Line
				}
			}
		}
		out = append(out, d)
	}
	return out
}
