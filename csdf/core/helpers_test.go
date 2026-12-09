package core_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

func mustParse(t *testing.T, text string) clause.And {
	t.Helper()
	f, err := clause.ParseStep2(text)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func assertErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one containing %q", err, want)
	}
}
