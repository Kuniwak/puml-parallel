// Package pyunicode is the character classes of Python's str methods
// (isspace, isalpha, isalnum, isdigit, isprintable) and the decimal digits
// int reads, as the Lean glue reads text by them (csdf/bmc/leanglue,
// LeanGlue/Unicode.lean, which tables.go is written from), so that a Go
// glue reads text as a Python glue does.
package pyunicode

//go:generate go run ./pyunicodegen/genpyunicode ../../bmc/leanglue/LeanGlue/Unicode.lean tables.go

import "sort"

func in(ranges [][2]rune, r rune) bool {
	k := sort.Search(len(ranges), func(k int) bool { return ranges[k][1] >= r })
	return k < len(ranges) && ranges[k][0] <= r
}

// IsSpace is str.isspace of the character r.
func IsSpace(r rune) bool { return in(space, r) }

// IsAlpha is str.isalpha of the character r.
func IsAlpha(r rune) bool { return in(alpha, r) }

// IsAlnum is str.isalnum of the character r.
func IsAlnum(r rune) bool { return in(alnum, r) }

// IsDigit is str.isdigit of the character r.
func IsDigit(r rune) bool { return in(digit, r) }

// IsPrintable is str.isprintable of the character r.
func IsPrintable(r rune) bool { return in(printable, r) }

// Decimal is the value of r as a decimal digit int reads; ok is false for
// any other character.
func Decimal(r rune) (int, bool) {
	for _, d := range decimal {
		if d[0] <= r && r <= d[1] {
			return int(r - d[2]), true
		}
	}
	return 0, false
}

// StrIsDigit is str.isdigit of s: not empty, every character a digit.
func StrIsDigit(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !IsDigit(r) {
			return false
		}
	}
	return true
}
