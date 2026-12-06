package tools

import "testing"

func TestQuotedList(t *testing.T) {
	testCases := map[string]struct {
		Names []string
		Want  string
	}{
		"two names are joined by and": {
			Names: []string{"a", "b"},
			Want:  `"a" and "b"`,
		},
		"more names are joined by commas, the last by and": {
			Names: []string{"a", "b", "c"},
			Want:  `"a", "b" and "c"`,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: none

			// Execute
			got := QuotedList(tc.Names)

			// Assert
			if got != tc.Want {
				t.Errorf("want %s, got %s", tc.Want, got)
			}
		})
	}
}
