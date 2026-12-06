package difflib_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/difflib"
)

func TestRatioIsWhatSequenceMatcherOfPythonSays(t *testing.T) {
	cases := map[string]struct {
		a, b string
		want float64
	}{
		"both empty":         {"", "", 1.0},
		"shifted by one":     {"abcd", "bcde", 0.75},
		"nothing in common":  {"abc", "xyz", 0.0},
		"one letter changed": {"hello", "hallo", 0.8},
		"only popular letters of a long b (autojunk)": {
			strings.Repeat("a", 150) + strings.Repeat("b", 60),
			strings.Repeat("b", 60) + strings.Repeat("a", 150),
			0.0,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := difflib.Ratio([]rune(c.a), []rune(c.b))

			// Assert
			if got != c.want {
				t.Errorf("Ratio(%q, %q) = %v; want %v", c.a, c.b, got, c.want)
			}
		})
	}
}
