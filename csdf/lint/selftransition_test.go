package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

func TestDefaultRulesHoldARuleOrNot(t *testing.T) {
	testCases := map[string]struct {
		ID   string
		Want bool
	}{
		"self-transition-repeatable": {ID: "self-transition-repeatable", Want: true},
		"no self-transition-post-breaks-guard; no glue can judge that a post keeps a guard":     {ID: "self-transition-post-breaks-guard", Want: false},
		"no self-transition-divergence; csdflivelockfree says whether a tau cycle is reachable": {ID: "self-transition-divergence", Want: false},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := false
			for _, r := range lint.DefaultRules(core.AsWritten) {
				if r.ID() == tc.ID {
					got = true
				}
			}

			// Assert
			if got != tc.Want {
				t.Errorf("want %s a default rule %v, got %v", tc.ID, tc.Want, got)
			}
		})
	}
}
