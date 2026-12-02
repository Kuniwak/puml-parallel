package cli

import (
	"strings"
	"testing"
)

func TestWarnerWarnsOncePerKey(t *testing.T) {
	// Setup
	var b strings.Builder
	w := NewWarner(&b)

	// Execute
	w.Warn("a", "first")
	w.Warn("a", "again")
	w.Warn("b", "second")

	// Assert
	if want := "Warning: first\nWarning: second\n"; b.String() != want {
		t.Errorf("want %q, got %q", want, b.String())
	}
}
