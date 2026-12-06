package refusals_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/refusals"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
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

func TestValidAlphabet(t *testing.T) {
	testCases := map[string]struct {
		Alphabet []tracesamp.Entry
		Says     string // "" when valid.
	}{
		"elements without a space": {Alphabet: []tracesamp.Entry{{Text: "a"}, {Text: "c?b"}}},
		"an element with a space":  {Alphabet: []tracesamp.Entry{{Text: "a"}, {Text: "c?big coin"}}, Says: "holds a space"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := refusals.ValidAlphabet(tc.Alphabet)

			// Assert
			if (tc.Says == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tc.Says)) {
				t.Errorf("ValidAlphabet = %v, want an error saying %q", err, tc.Says)
			}
		})
	}
}
