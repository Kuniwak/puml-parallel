// Package formstest is what a test comparing forms needs: their equality
// as JSON, failing the test on a form that is no JSON.
package formstest

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
)

// Same says whether a and b are the same JSON (forms.Equal), failing t on
// a form that is no JSON.
func Same(t testing.TB, a, b any) bool {
	t.Helper()
	same, err := forms.Equal(a, b)
	if err != nil {
		t.Fatal(err)
	}
	return same
}
