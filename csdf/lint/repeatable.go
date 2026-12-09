package lint

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
)

// SelfTransitionRepeatableRule reports every self-transition on an event
// other than tau: the step can occur again and again while its guard holds,
// and only the author knows whether that is meant. Atoms are never
// evaluated, so no guard narrows it; an author who means the repetition
// says why by a CSDF-LINT-DISABLE line.
type SelfTransitionRepeatableRule struct{}

func (SelfTransitionRepeatableRule) ID() string { return "self-transition-repeatable" }

func (SelfTransitionRepeatableRule) Description() string {
	return "A self-transition on an observable event can occur again and again while its guard holds."
}

func (r SelfTransitionRepeatableRule) Check(in *Input) []Finding {
	if in.Diagram == nil {
		return nil
	}
	var findings []Finding
	for _, edge := range in.Diagram.Edges {
		if edge.Src != edge.Dst || edge.Event.Channel == core.Tau {
			continue
		}
		findings = append(findings, Finding{
			Row: lintreport.Row{
				File:      in.File,
				StartLine: core.LineIn(edge.Drawn, in.File),
				EndLine:   core.LineIn(edge.Drawn, in.File),
				RuleID:    r.ID(),
				Severity:  SeverityHint,
				Message: fmt.Sprintf(
					"State `%s` has a self-transition on `%s`. This self-transition can occur again and again while its guard holds. Is the repetition (or observation) intended? If it is, say why on the line before the edge with ' CSDF-LINT-DISABLE %s REASON; if not, send the edge to a second state, or write a guard its post makes false.",
					edge.Src, edge.Event.Label(), r.ID(),
				),
			},
			EdgeLine: core.LineIn(edge.Drawn, in.File),
		})
	}
	return findings
}
