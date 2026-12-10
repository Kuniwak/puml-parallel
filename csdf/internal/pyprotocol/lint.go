package pyprotocol

import "github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"

// LintAnswer is the answer to lint or lint_function of an atom the glue
// refuses for the reason why, nil when it does not.
func LintAnswer(why *string) *pyvalue.Object {
	if why == nil {
		return pyvalue.Obj("ok", true)
	}
	return pyvalue.Obj("ok", false, "why", *why)
}
