package isabelle_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
)

func TestStringIsQuotedWhereIsabelleCanElseItsBytes(t *testing.T) {
	tests := map[string]struct {
		s, want string
	}{
		"plain ascii":   {"a b", "''a b''"},
		"the empty one": {"", "''''"},
		"a quote":       {"'", "[CHR 0x27]"},
		"a backslash":   {`\`, "[CHR 0x5C]"},
		"non-ascii":     {"é", "[CHR 0xC3, CHR 0xA9]"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := isabelle.String(tt.s)

			// Assert
			if got != tt.want {
				t.Errorf("want %s, got %s", tt.want, got)
			}
		})
	}
}

func TestQuotedLiteralSpellsStringsAndKeysAsString(t *testing.T) {
	// Execute
	got := isabelle.QuotedLiteral.Object([]string{"k"}, []string{isabelle.QuotedLiteral.String("v")})

	// Assert
	if want := "ValDict [(''k'', ValString ''v'')]"; got != want {
		t.Errorf("want %s, got %s", want, got)
	}
}
