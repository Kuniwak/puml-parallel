package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

func TestDefaultRulesHoldNoSelfTransitionPostBreaksGuard(t *testing.T) {
	for _, r := range lint.DefaultRules() {
		if r.ID() == "self-transition-post-breaks-guard" {
			t.Error("self-transition-post-breaks-guard is a default rule; no glue can judge that a post keeps a guard")
		}
	}
}
