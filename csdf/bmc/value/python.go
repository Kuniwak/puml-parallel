package value

import (
	"slices"
	"strconv"
	"strings"
)

// PythonStr is v as csdfirbmc writes a field's value in an event as taken
// (csdfbmc/explore.py, _label): Python's str of the value as JSON would
// carry it, a tuple and a set as a list, a set sorted, a map as an object.
func PythonStr(v *Value) string {
	if v.Kind() == KindString {
		return v.Str()
	}
	return pyRepr(v)
}

// PythonRepr is Python's repr of v as csdfbmc.values holds it: a tuple in
// parentheses, a set as a frozenset, a map with its keys as they are, a
// rec as the map of its fields. PythonStr, which writes a value as JSON
// would carry it, writes a tuple and a set as a list and a key as a
// string instead.
func PythonRepr(v *Value) string {
	switch v.Kind() {
	case KindTuple:
		if v.Len() == 1 {
			return "(" + PythonRepr(v.Elem(0)) + ",)"
		}
		return "(" + joined(v.elems, PythonRepr) + ")"
	case KindSet:
		if v.Len() == 0 {
			return "frozenset()"
		}
		return "frozenset({" + joined(slices.Collect(v.Members()), PythonRepr) + "})"
	case KindRec:
		return PythonRepr(v.Fields())
	case KindLeftOut:
		return v.String()
	case KindMap:
		var parts []string
		for k, x := range v.InOrder() {
			parts = append(parts, PythonRepr(k)+": "+PythonRepr(x))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return pyRepr(v)
}

// PythonEncodedRepr is Python's repr of v as csdfirbmc encodes it
// (csdfbmc.values.encode): a tuple and a set as a list, a string quoted,
// as csdfirbmc writes a value it names in a message, `{encode(v)!r}`.
// PythonRepr writes v as csdfbmc.values holds it instead.
func PythonEncodedRepr(v *Value) string { return pyRepr(v) }

// PythonList is Python's repr of the list of vs as csdfirbmc encodes them,
// as csdfirbmc writes the values of a state or of a valuation.
func PythonList(vs []*Value) string { return pyRepr(Tuple(vs...)) }

// pyRepr is Python's repr of v as JSON would carry it.
func pyRepr(v *Value) string {
	switch v.Kind() {
	case KindNull:
		return "None"
	case KindLeftOut:
		return "{'left_out': True}"
	case KindBool:
		if v.Truth() {
			return "True"
		}
		return "False"
	case KindInt:
		return v.String()
	case KindFloat:
		return PythonFloat(v.Float64())
	case KindString:
		return PythonQuote(v.Str())
	case KindTuple, KindSet:
		var parts []string
		for e := range v.Elems() {
			parts = append(parts, pyRepr(e))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case KindMap:
		var parts []string
		for k, x := range v.InOrder() {
			parts = append(parts, PythonQuote(PythonStr(k))+": "+pyRepr(x))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case KindRec:
		return "{'at': " + PythonQuote(v.State()) + ", 'fields': " + pyRepr(v.Fields()) + "}"
	}
	return v.String()
}

// PythonFloat is Python's repr of f: its shortest digits, in positional
// notation from 1e-4 up to 1e16 and in scientific notation beyond.
func PythonFloat(f float64) string {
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

// PythonQuote is Python's repr of s: in single quotes, or in double quotes
// when s holds a single quote and no double quote.
func PythonQuote(s string) string {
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
