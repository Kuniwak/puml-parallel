package coretest

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// MustParse is the clause text writes in the grammar of step 2; a text
// that does not parse fails t.
func MustParse(t testing.TB, text string) clause.And {
	t.Helper()
	f, err := clause.ParseStep2(text)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// AssertErrorContains fails t unless err is an error whose text contains
// want.
func AssertErrorContains(t testing.TB, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one containing %q", err, want)
	}
}
