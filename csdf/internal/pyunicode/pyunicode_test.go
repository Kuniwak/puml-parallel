package pyunicode_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyunicode"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyunicode/pyunicodegen"
)

func TestTheTablesAreThoseOfTheLeanGlue(t *testing.T) {
	// Setup
	lean, err := os.ReadFile(filepath.Join("..", "..", "bmc", "leanglue", "LeanGlue", "Unicode.lean"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("tables.go")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	want, err := pyunicodegen.Tables(string(lean))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Error("tables.go is not the tables of LeanGlue/Unicode.lean; write it again with go generate ./csdf/internal/pyunicode")
	}
}

func TestTheClassesReadAsPythonsStrMethods(t *testing.T) {
	tests := []struct {
		name  string
		class func(rune) bool
		r     rune
		want  bool
	}{
		{"'²' is a digit", pyunicode.IsDigit, '²', true},
		{"'\\x1c' is a space", pyunicode.IsSpace, '\x1c', true},
		{"'\\u200b' is no space", pyunicode.IsSpace, '​', false},
		{"'鍵' is alphabetic", pyunicode.IsAlpha, '鍵', true},
		{"'_' is not alphanumeric", pyunicode.IsAlnum, '_', false},
		{"'é' is printable", pyunicode.IsPrintable, 'é', true},
		{"'\\x7f' is not printable", pyunicode.IsPrintable, '\x7f', false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got := tt.class(tt.r)

			// Assert
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecimalIsTheValueOfADecimalDigitOnly(t *testing.T) {
	tests := []struct {
		name   string
		r      rune
		want   int
		wantOK bool
	}{
		{"'٣' is 3", '٣', 3, true},
		{"'²' is no decimal", '²', 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got, ok := pyunicode.Decimal(tt.r)

			// Assert
			if ok != tt.wantOK || (ok && got != tt.want) {
				t.Errorf("got %v, %v; want %v, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestStrIsDigitIsFalseOfTheEmptyString(t *testing.T) {
	// Execute
	got := pyunicode.StrIsDigit("")

	// Assert
	if got {
		t.Error("got true, want false")
	}
}
