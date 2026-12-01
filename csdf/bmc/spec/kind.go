package spec

import (
	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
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
func IsInstance(v *value.Value) bool {
	return v.Kind() == value.KindRec || v.Kind() == value.KindInstance
}

// Truthy is bool(v): false for null, false, a zero, and an empty string,
// tuple, set, map or instance; true for any other value. A value left out
// by the cone of influence is a TypeError.
func Truthy(v *value.Value) bool {
	switch v.Kind() {
	case value.KindNull:
		return false
	case value.KindBool:
		return v.Truth()
	case value.KindInt, value.KindFloat:
		return value.AsBigFloat(v).Sign() != 0
	case value.KindString:
		return v.Str() != ""
	case value.KindLeftOut:
		throw(TypeError, "Truthy reads a value, not one the cone of influence left out")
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
// of it (value.PythonRepr).
func Text(v *value.Value) string {
	if v.Kind() == value.KindString {
		return v.Str()
	}
	return value.PythonRepr(v)
}
