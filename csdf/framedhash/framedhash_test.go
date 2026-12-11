package framedhash

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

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
			a, b := SHA256Hex(c.a...), SHA256Hex(c.b...)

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
	if got := hex.EncodeToString(h.Sum(nil)); got != SHA256Hex("a", "b") {
		t.Error("writing parts in two calls differs from writing them in one")
	}
}
