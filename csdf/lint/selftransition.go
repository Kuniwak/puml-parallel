package lint

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// SelfTransitionPostBreaksGuardRule reports a transition from a state back
// to itself whose post may make its own guard false. A self-transition says
// the system is in the same situation after the event as before it; if the
// post falsifies the guard, it is not - the edge is enabled once and then
// not again - and the two situations are two states written as one.
//
// Whether the post falsifies the guard depends on atoms, which are never
// evaluated here. What the skeleton decides is the converse: a post that
// keeps every state variable the guard reads, by @eq(v', v) or by @frame(v', v)
// without keys, keeps the guard, since an atom reads only its holes. Such an
// edge, and one whose guard reads nothing, is not reported; every other
// self-transition is a HINT naming the state variables not kept. A field
// of the event or a constant the guard reads is not the state's, so it
// does not make the guard false again on the same event.
//
// In the post mode next-state-func a post is a function the rule does not
// evaluate, so it keeps nothing the rule can see: a self-transition whose
// guard reads a state variable is a HINT saying the guard is not checked
// under next-state-func.
type SelfTransitionPostBreaksGuardRule struct{}

func (SelfTransitionPostBreaksGuardRule) ID() string { return "self-transition-post-breaks-guard" }

func (SelfTransitionPostBreaksGuardRule) Description() string {
	return "A self-transition whose post does not keep what its guard reads may be two states written as one."
}

func (r SelfTransitionPostBreaksGuardRule) Check(in *Input) []Finding {
	if in.Diagram == nil {
		return nil
	}

	var findings []Finding
	for _, edge := range in.Diagram.Edges {
		if edge.Src != edge.Dst {
			continue
		}
		nextStateFunc := in.Diagram.PostMode == core.PostModeNextStateFunc
		kept := edge
		if nextStateFunc {
			// A next-state function keeps nothing the rule can see.
			kept.Post = clause.And{}
		}
		loose := kept.NotKept(in.Diagram.Vars[edge.Src])
		if len(loose) == 0 {
			continue
		}
		guard, gErr := clause.Print(edge.Guard)
		post, pErr := clause.Print(edge.Post)
		if err := errors.Join(gErr, pErr); err != nil {
			findings = append(findings, Finding{
				File:      in.File,
				StartLine: edge.Line,
				EndLine:   edge.Line,
				EdgeLine:  edge.Line,
				RuleID:    r.ID(),
				Severity:  SeverityError,
				Message: fmt.Sprintf(
					"The self-transition of state `%s` on `%s` has a clause that cannot be printed: %s. A diagram the reader read always prints, so this is a bug of csdflint; please report it.",
					edge.Src, edge.Event.Label(), err,
				),
			})
			continue
		}
		if nextStateFunc {
			findings = append(findings, Finding{
				File:      in.File,
				StartLine: edge.Line,
				EndLine:   edge.Line,
				EdgeLine:  edge.Line,
				RuleID:    r.ID(),
				Severity:  SeverityHint,
				Message: fmt.Sprintf(
					"State `%s` has a self-transition on `%s` guarded by `%s`, which reads %s, and its post `%s` is a next-state function, which csdflint does not evaluate: whether the guard holds again after the step is not checked under next-state-func. Evaluate the guard on each state the function returns from a state where the guard holds: if it can be false, `%[1]s` is two states - the one where the guard holds and the one after the post - and the edge should go to a second state. If it always holds again, say so on the line before the edge with ' CSDF-LINT-DISABLE %[6]s REASON.",
					edge.Src, edge.Event.Label(), guard, quoted(loose, ", "), post, r.ID(),
				),
			})
			continue
		}
		findings = append(findings, Finding{
			File:      in.File,
			StartLine: edge.Line,
			EndLine:   edge.Line,
			EdgeLine:  edge.Line,
			RuleID:    r.ID(),
			Severity:  SeverityHint,
			Message: fmt.Sprintf(
				"State `%s` has a self-transition on `%s` guarded by `%s` whose post `%s` does not keep %s, which the guard reads, so the guard may be false after the step. Assume the guard holds, apply the post, and evaluate the guard again: if it can be false, `%[1]s` is two states - the one where the guard holds and the one after the post - and the edge should go to a second state. If the guard always holds again, keep what it reads with @eq(v', v) in the post, or leave the loop as it is.",
				edge.Src, edge.Event.Label(), guard, post, quoted(loose, ", "),
			),
		})
	}
	return findings
}

// quoted is names each in backquotes, joined by sep.
func quoted(names []string, sep string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = "`" + n + "`"
	}
	return strings.Join(q, sep)
}
