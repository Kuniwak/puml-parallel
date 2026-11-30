package spec

import (
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// IsNone is v is None.
func IsNone(v *value.Value) bool { return v.Kind() == value.KindNull }

// IsBool is isinstance(v, bool).
func IsBool(v *value.Value) bool { return v.Kind() == value.KindBool }

// IsInt is isinstance(v, int) of a value that is no truth value.
func IsInt(v *value.Value) bool { return v.Kind() == value.KindInt }

// IsFloat is isinstance(v, float).
func IsFloat(v *value.Value) bool { return v.Kind() == value.KindFloat }

// IsStr is isinstance(v, str).
func IsStr(v *value.Value) bool { return v.Kind() == value.KindString }

// IsTuple is isinstance(v, tuple).
func IsTuple(v *value.Value) bool { return v.Kind() == value.KindTuple }

// IsSet is isinstance(v, (set, frozenset)).
func IsSet(v *value.Value) bool { return v.Kind() == value.KindSet }

// IsMap is isinstance(v, dict) of a value that is no instance.
func IsMap(v *value.Value) bool { return v.Kind() == value.KindMap }

// IsInstance says whether v is an instance of a family.
func IsInstance(v *value.Value) bool { return v.Kind() == value.KindRec }

// Truthy is bool(v): false for null, false, a zero, and an empty string,
// tuple, set, map or instance; true for any other value.
func Truthy(v *value.Value) bool {
	switch v.Kind() {
	case value.KindNull:
		return false
	case value.KindBool:
		return v.Truth()
	case value.KindInt, value.KindFloat:
		return number(v).Sign() != 0
	case value.KindString:
		return v.Str() != ""
	case value.KindLeftOut:
		return true
	}
	return Len(v) > 0
}

// Cond is then() if c else otherwise(): only the branch c takes is
// evaluated, so the other may read what is not there.
func Cond(c bool, then, otherwise func() *value.Value) *value.Value {
	if c {
		return then()
	}
	return otherwise()
}

// Text is str(v): a string as its text; any other value as Python's repr
// of it, a set as a frozenset and an instance as the map of its fields.
func Text(v *value.Value) string {
	if v.Kind() == value.KindString {
		return v.Str()
	}
	return repr(v)
}

// repr is Python's repr of v.
func repr(v *value.Value) string {
	switch v.Kind() {
	case value.KindNull:
		return "None"
	case value.KindBool:
		if v.Truth() {
			return "True"
		}
		return "False"
	case value.KindFloat:
		return value.PythonFloat(v.Float64())
	case value.KindString:
		return value.PythonQuote(v.Str())
	case value.KindTuple:
		if v.Len() == 1 {
			return "(" + repr(v.Elem(0)) + ",)"
		}
		return "(" + joined(Iter(v)) + ")"
	case value.KindSet:
		if v.Len() == 0 {
			return "frozenset()"
		}
		return "frozenset({" + joined(Iter(v)) + "})"
	case value.KindMap, value.KindRec:
		var parts []string
		for k, x := range entries(v, "Text").Entries() {
			parts = append(parts, repr(k)+": "+repr(x))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return v.String()
}

// joined is the reprs of vs, joined by commas.
func joined(vs []*value.Value) string {
	parts := make([]string, len(vs))
	for i, x := range vs {
		parts[i] = repr(x)
	}
	return strings.Join(parts, ", ")
}
