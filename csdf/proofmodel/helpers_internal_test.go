package proofmodel

import (
	"slices"
	"testing"
)

func TestSortedImportsAreTheTheoriesOfTheFilesInTheOrderOfTheirNames(t *testing.T) {
	// Execute
	got := sortedImports([]string{"Zeta.thy", "Alpha.thy"}, ".thy")

	// Assert
	if want := []string{"Alpha", "Zeta"}; !slices.Equal(got, want) {
		t.Errorf("sortedImports = %v; want %v", got, want)
	}
}

func TestLeanFunBindsNothingOfABodyFalse(t *testing.T) {
	tests := map[string]struct {
		body, want string
	}{
		"False":   {"False", "fun _ => False"},
		"another": {"s.csdf_control = \"a\"", "fun s => s.csdf_control = \"a\""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := leanFun("s", tc.body)

			// Assert
			if got != tc.want {
				t.Errorf("leanFun = %q; want %q", got, tc.want)
			}
		})
	}
}
