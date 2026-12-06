package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

func TestDefaultRulesHoldNoSelfTransitionPostBreaksGuard(t *testing.T) {
	for _, r := range lint.DefaultRules(core.AsWritten) {
		if r.ID() == "self-transition-post-breaks-guard" {
			t.Error("self-transition-post-breaks-guard is a default rule; no glue can judge that a post keeps a guard")
		}
	}
}

func TestDefaultRulesHoldNoSelfTransitionDivergence(t *testing.T) {
	for _, r := range lint.DefaultRules(core.AsWritten) {
		if r.ID() == "self-transition-divergence" {
			t.Error("self-transition-divergence is a default rule; csdflivelockfree says whether a tau cycle is reachable")
		}
	}
}
