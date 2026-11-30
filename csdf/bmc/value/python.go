package value

import (
	"strconv"
	"strings"
)

// PythonStr is v as csdfbmc writes a field's value in an event as taken
// (csdfbmc/explore.py, _label): Python's str of the value as JSON would
// carry it, a tuple and a set as a list, a set sorted, a map as an object.
func PythonStr(v *Value) string {
	if v.Kind() == KindString {
		return v.Str()
	}
	return PythonRepr(v)
}

// PythonRepr is Python's repr of v as JSON would carry it.
func PythonRepr(v *Value) string {
	switch v.Kind() {
	case KindNull:
		return "None"
	case KindBool:
		if v.Truth() {
			return "True"
		}
		return "False"
	case KindInt:
		return v.String()
	case KindFloat:
		return pyFloat(v.Float64())
	case KindString:
		return pyString(v.Str())
	case KindTuple, KindSet:
		var parts []string
		for e := range v.Elems() {
			parts = append(parts, PythonRepr(e))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case KindMap:
		var parts []string
		for k, x := range v.InOrder() {
			parts = append(parts, pyString(PythonStr(k))+": "+PythonRepr(x))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case KindRec:
		return "{'at': " + pyString(v.State()) + ", 'fields': " + PythonRepr(v.Fields()) + "}"
	}
	return v.String()
}

// pyFloat is Python's repr of f: its shortest digits, in positional
// notation from 1e-4 up to 1e16 and in scientific notation beyond.
func pyFloat(f float64) string {
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, exp, _ := strings.Cut(e, "e")
	x, _ := strconv.Atoi(exp)
	if x < -4 || x >= 16 {
		sign := "+"
		if x < 0 {
			sign, x = "-", -x
		}
		return mant + "e" + sign + strconv.Itoa(x/10) + strconv.Itoa(x%10)
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.ContainsAny(s, ".") {
		s += ".0"
	}
	return s
}

// pyString is Python's repr of s: in single quotes, or in double quotes
// when s holds a single quote and no double quote.
func pyString(s string) string {
	q := byte('\'')
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		q = '"'
	}
	var b strings.Builder
	b.WriteByte(q)
	for _, r := range s {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case r == rune(q):
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			b.WriteString(`\x` + strconv.FormatInt(int64(r)|0x100, 16)[1:])
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte(q)
	return b.String()
}
