package pyvalue_test

import (
	"math/big"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// said is the Python exception err is, as "Class: message", or the repr of
// v when err is nil.
func said(v any, err error) string {
	if err != nil {
		e, ok := err.(*pyvalue.Error)
		if !ok {
			return "not a Python error: " + err.Error()
		}
		return e.Class + ": " + e.Msg
	}
	return pyvalue.Repr(v)
}

func obj() *pyvalue.Object { return pyvalue.Obj("a", "x") }

// The wants are what Python 3 says of the subscription.
func TestSubscriptIsWhatPythonSaysOfVOfKey(t *testing.T) {
	tests := map[string]struct {
		v, key any
		want   string
	}{
		"a list by an index":            {pyvalue.List{"a", "b"}, pyvalue.IntOf(1), "'b'"},
		"a list from its end":           {pyvalue.List{"a", "b"}, pyvalue.IntOf(-1), "'b'"},
		"a list past its end":           {pyvalue.List{"a"}, pyvalue.IntOf(1), "IndexError: list index out of range"},
		"a list by a bool":              {pyvalue.List{"a", "b"}, true, "'b'"},
		"a list by a string":            {pyvalue.List{"a"}, "x", "TypeError: list indices must be integers or slices, not str"},
		"a string by an index":          {"ab", pyvalue.IntOf(0), "'a'"},
		"a string past its end":         {"ab", pyvalue.IntOf(2), "IndexError: string index out of range"},
		"a dict by its key":             {obj(), "a", "'x'"},
		"a dict by another key":         {obj(), "b", "KeyError: 'b'"},
		"a dict by an index":            {obj(), pyvalue.IntOf(0), "KeyError: 0"},
		"an int, which is no container": {pyvalue.IntOf(1), pyvalue.IntOf(0), "TypeError: 'int' object is not subscriptable"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := said(pyvalue.Subscript(tt.v, tt.key))

			// Assert
			if got != tt.want {
				t.Errorf("want %s, got %s", tt.want, got)
			}
		})
	}
}

func TestSliceFromIsWhatPythonSaysOfVFromStart(t *testing.T) {
	tests := map[string]struct {
		v     any
		start int
		want  string
	}{
		"a list":        {pyvalue.List{"a", "b"}, 1, "['b']"},
		"an empty list": {pyvalue.List{}, 1, "[]"},
		"a string":      {"ab", 1, "['b']"},
		"an int":        {pyvalue.IntOf(1), 1, "TypeError: 'int' object is not subscriptable"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			xs, err := pyvalue.SliceFrom(tt.v, tt.start)

			// Assert
			if got := said(pyvalue.List(xs), err); got != tt.want {
				t.Errorf("want %s, got %s", tt.want, got)
			}
		})
	}
}

func TestAddIsWhatPythonSaysOfXPlusY(t *testing.T) {
	tests := map[string]struct {
		x, y any
		op   string
		want string
	}{
		"two strings":         {"a", "b", "+", "'ab'"},
		"two lists":           {pyvalue.List{"a"}, pyvalue.List{"b"}, "+", "['a', 'b']"},
		"a string and an int": {"a", pyvalue.IntOf(1), "+", `TypeError: can only concatenate str (not "int") to str`},
		"a list and a string": {pyvalue.List{}, "a", "+", `TypeError: can only concatenate list (not "str") to list`},
		"an int and a string": {pyvalue.IntOf(1), "a", "+=", "TypeError: unsupported operand type(s) for +=: 'int' and 'str'"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := said(pyvalue.Add(tt.x, tt.y, tt.op))

			// Assert
			if got != tt.want {
				t.Errorf("want %s, got %s", tt.want, got)
			}
		})
	}
}

func TestLdexpIsWhatPythonSaysOfMathLdexp(t *testing.T) {
	huge, _ := new(big.Int).SetString("1"+strings.Repeat("0", 400), 10)
	tests := map[string]struct {
		sig, exp *big.Int
		want     string
	}{
		"three halves":          {big.NewInt(3), big.NewInt(-1), "1.5"},
		"zero to any power":     {big.NewInt(0), big.NewInt(1 << 40), "0.0"},
		"past the floats":       {big.NewInt(1), big.NewInt(2000), "OverflowError: math range error"},
		"below the floats":      {big.NewInt(1), big.NewInt(-1 << 40), "0.0"},
		"a significand too big": {huge, big.NewInt(0), "OverflowError: int too large to convert to float"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyvalue.Ldexp(tt.sig, tt.exp)

			// Assert
			if s := said(got, err); s != tt.want {
				t.Errorf("want %s, got %s", tt.want, s)
			}
		})
	}
}

func TestParseIntIsWhatPythonSaysOfIntOfAString(t *testing.T) {
	tests := map[string]struct {
		s    string
		want string
	}{
		"ascii digits":  {"042", "42"},
		"arabic digits": {"٣٤", "34"},
		"a superscript": {"²", "ValueError: invalid literal for int() with base 10: '²'"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyvalue.ParseInt(tt.s)

			// Assert
			var v any
			if err == nil {
				v = pyvalue.Int{N: got}
			}
			if s := said(v, err); s != tt.want {
				t.Errorf("want %s, got %s", tt.want, s)
			}
		})
	}
}

func TestOnlyKeyIsTheKeyAndValueOfAnObjectOfOneKey(t *testing.T) {
	tests := map[string]struct {
		form any
		want string
	}{
		"one key":    {pyvalue.Obj("atom", "x"), "atom 'x'"},
		"two keys":   {pyvalue.Obj("a", "x", "b", "y"), "ValueError: a form or a term is an object of one key, not {'a': 'x', 'b': 'y'}"},
		"not an obj": {"x", "ValueError: a form or a term is an object of one key, not 'x'"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			key, v, err := pyvalue.OnlyKey(tt.form)

			// Assert
			got := said(v, err)
			if err == nil {
				got = string(key) + " " + got
			}
			if got != tt.want {
				t.Errorf("want %s, got %s", tt.want, got)
			}
		})
	}
}

func TestArgListIsTheListOfTheArgumentsOfAConstruct(t *testing.T) {
	tests := map[string]struct {
		args any
		want string
	}{
		"a list":   {pyvalue.List{"x"}, "['x']"},
		"a string": {"x", "ValueError: the arguments of a construct are a list, not 'x'"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyvalue.ArgList(tt.args)

			// Assert
			if s := said(got, err); s != tt.want {
				t.Errorf("want %s, got %s", tt.want, s)
			}
		})
	}
}
