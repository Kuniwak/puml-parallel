// Package lint checks a Composable State Diagram and reports what is wrong with
// it, or what only looks wrong. It has two readers: a person or a CI job, which
// wants a verdict, and an AI asked to review its own diagram, which wants to be
// told what to look at. Both read the same findings, so a message says what is
// suspicious and what would settle it, not just that something is.
//
// The rules are a slice, so adding one is adding a Rule to DefaultRules.
package lint

import "github.com/Kuniwak/puml-parallel/v14/lintreport"

// Severity says how sure a finding is, as every linter says it.
type Severity = lintreport.Severity

// The severities, as lintreport defines them.
const (
	SeverityError        = lintreport.SeverityError
	SeverityWarn         = lintreport.SeverityWarn
	SeverityHint         = lintreport.SeverityHint
	SeverityStyleProblem = lintreport.SeverityStyleProblem
)

// Finding is one thing a rule has to say about one span of one file.
// EdgeLine is the line of the edge the finding is about, the start edge
// included, 0 when it is about no edge or about an end edge, which keeps no
// line; a CSDF-LINT-DISABLE line is matched by it.
type Finding struct {
	File      string
	StartLine int
	EndLine   int
	EdgeLine  int
	RuleID    string
	Severity  Severity
	Message   string
}
