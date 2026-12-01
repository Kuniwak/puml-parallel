package clause

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFreeVarsOfTermsAreTheVariablesTheTermsRead(t *testing.T) {
	// Setup: counters[k].n, k and a bound index.
	ts := []Term{Field{Of: Index{Map: Free{Name: "counters"}, Key: Free{Name: "k"}}, Name: "n"}, Free{Name: "k"}, Bound{Index: 0}}

	// Execute
	got := FreeVarsOfTerms(ts)

	// Assert
	if d := cmp.Diff([]Free{{Name: "counters"}, {Name: "k"}}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
