package framedhash

import (
	"crypto/sha256"
	"testing"
)

func sum(parts ...string) string {
	h := sha256.New()
	Write(h, parts...)
	return string(h.Sum(nil))
}

func TestWriteTellsListsOfPartsApart(t *testing.T) {
	cases := []struct {
		name string
		a, b []string
	}{
		{"parts cut elsewhere", []string{"ab", "c"}, []string{"a", "bc"}},
		{"an empty part more", []string{"a"}, []string{"a", ""}},
		{"parts joined", []string{"a", "b"}, []string{"ab"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			a, b := sum(c.a...), sum(c.b...)

			// Assert
			if a == b {
				t.Errorf("%q and %q write the same bytes", c.a, c.b)
			}
		})
	}
}

func TestWriteInTwoCallsIsWriteInOne(t *testing.T) {
	// Setup
	h := sha256.New()

	// Execute
	Write(h, "a")
	Write(h, "b")

	// Assert
	if got := string(h.Sum(nil)); got != sum("a", "b") {
		t.Error("writing parts in two calls differs from writing them in one")
	}
}
