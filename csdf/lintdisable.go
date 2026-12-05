package csdf

// LintDisable is a CSDF-LINT-DISABLE line at Line: it disables Rule on the
// edge at EdgeLine, the next line, for Reason; EdgeLine is 0 when the next
// line is no edge (docs/NO_BUILTIN_SYNTAX.md, Lint suppression).
type LintDisable struct {
	Line     int
	Rule     string
	Reason   string
	EdgeLine int
}

// LintDisables is the CSDF-LINT-DISABLE lines of the body of tree, in
// source order, each bound to the edge written on the next line, if any.
func LintDisables(tree *SyntaxTree) []LintDisable {
	var out []LintDisable
	for i, e := range tree.Body {
		l, ok := e.(*LintDisableSyntax)
		if !ok {
			continue
		}
		d := LintDisable{Line: l.Line, Rule: l.Rule, Reason: l.Reason}
		if i+1 < len(tree.Body) {
			if edge, ok := tree.Body[i+1].(*EdgeSyntax); ok && edge.Line == l.Line+1 {
				d.EdgeLine = edge.Line
			}
		}
		out = append(out, d)
	}
	return out
}
