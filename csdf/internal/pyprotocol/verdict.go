package pyprotocol

import "github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"

// VerdictAnswer is the answer a glue writes of a verdict over field, ok of
// lint and lint_function or symmetric of symmetric and module_symmetric,
// as glue.Verdict reads it: {field: true} when why is nil, else {field:
// false, "why": why}.
func VerdictAnswer(field string, why *string) *pyvalue.Object {
	if why == nil {
		return pyvalue.Obj(field, true)
	}
	return pyvalue.Obj(field, false, "why", *why)
}
