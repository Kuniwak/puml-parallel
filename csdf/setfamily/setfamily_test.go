package setfamily_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/setfamily"
	"github.com/google/go-cmp/cmp"
)

func TestFamiliesShouldKeepTheirExtremalMembersAndMinimalTransversals(t *testing.T) {
	family := []setfamily.Set{{0}, {0, 1}, {1, 2}, {0, 1}}
	testCases := map[string]struct {
		of   func([]setfamily.Set) []setfamily.Set
		want []setfamily.Set
	}{
		"the subset-maximal members": {of: setfamily.Maximal, want: []setfamily.Set{{0, 1}, {1, 2}}},
		"the subset-minimal members": {of: setfamily.Minimal, want: []setfamily.Set{{0}, {1, 2}}},
		"the minimal transversals":   {of: setfamily.Transversals, want: []setfamily.Set{{0, 1}, {0, 2}}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.of(family)

			// Assert
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNamedShouldReplaceEachPositionByItsElement(t *testing.T) {
	// Setup
	sets := []setfamily.Set{{0, 2}, {}}

	// Execute
	got := setfamily.Named(sets, []string{"a", "b", "c"})

	// Assert
	if diff := cmp.Diff([][]string{{"a", "c"}, {}}, got); diff != "" {
		t.Errorf("Named() mismatch (-want +got):\n%s", diff)
	}
}
