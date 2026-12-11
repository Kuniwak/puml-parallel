package refusals_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/refusals"
)

func TestReasonExplain(t *testing.T) {
	testCases := map[string]struct {
		Reason refusals.Reason
		Want   string
	}{
		"Truncated":              {refusals.Truncated, "the bound of 3 cut short the sets after the trace"},
		"NoStableState":          {refusals.NoStableState, "no state after the trace is stable, so it has no failure"},
		"OnlyEmptyRefusal":       {refusals.OnlyEmptyRefusal, "every stable state after the trace accepts the whole alphabet, and the empty refusal cannot be written"},
		"EveryRefusalNonFailure": {refusals.EveryRefusalNonFailure, "no state after the trace is stable, so every refusal is a non-failure, and the least, the empty one, cannot be written"},
		"NoNonFailure":           {refusals.NoNonFailure, "a stable state after the trace refuses the whole alphabet, so no refusal is a non-failure"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.Reason.Explain(refusals.AtMost(3))

			// Assert
			if got != tc.Want {
				t.Errorf("Explain(3) = %q, want %q", got, tc.Want)
			}
		})
	}
}
