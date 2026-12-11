package cst

// LintDisable is a CSDF-LINT-DISABLE line at Line: it disables Rule on the
// edge at EdgeLine, the line right after the run of CSDF-LINT-DISABLE and
// hint lines it is in, for Reason; the start edge is an edge as any other. EdgeLine
// is 0 when that line is no edge (docs/NO_BUILTIN_SYNTAX.md, Lint suppression).
type LintDisable struct {
	Line     int
	Rule     string
	Reason   string
	EdgeLine int
}

// LintDisables is the CSDF-LINT-DISABLE lines of the body of tree, in
// source order, each bound to the edge written right after its run of
// consecutive CSDF-LINT-DISABLE and hint lines, if any.
func LintDisables(tree *SyntaxTree) []LintDisable {
	var out []LintDisable
	for i, e := range tree.Body {
		l, ok := e.(*LintDisableSyntax)
		if !ok {
			continue
		}
		d := LintDisable{Line: l.Line, Rule: l.Rule, Reason: l.Reason}
		switch edge := AfterRun(tree.Body, i).(type) {
		case *EdgeSyntax:
			d.EdgeLine = edge.Line
		case *StartEdgeSyntax:
			d.EdgeLine = edge.Line
		}
		out = append(out, d)
	}
	return out
}

// AfterRun is the element of body on the line right after the run of
// consecutive lines of the run's kinds that body[i] is in, nil when that
// line holds none.
func AfterRun(body []Element, i int) Element {
	j, line := i+1, body[i].Position().Line
	for j < len(body) {
		if !inRun(body[j]) || body[j].Position().Line != line+1 {
			break
		}
		j, line = j+1, body[j].Position().Line
	}
	if j < len(body) && body[j].Position().Line == line+1 {
		return body[j]
	}
	return nil
}

// inRun says whether e is a line of a run before an edge: a
// CSDF-LINT-DISABLE or a hint line (docs/NEXT_STATE_FUNCTIONS.md,
// unchanged and copies).
func inRun(e Element) bool {
	switch e.(type) {
	case *LintDisableSyntax, *UnchangedSyntax, *CopiesSyntax, *ReadsSyntax:
		return true
	}
	return false
}
