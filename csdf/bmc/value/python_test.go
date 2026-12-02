package value

import (
	"slices"
	"testing"
)

func TestPythonReprWritesAValueAsPythonsRepr(t *testing.T) {
	cases := []struct {
		v    *Value
		want string
	}{
		{Null, "None"}, {Bool(true), "True"}, {Int(-3), "-3"}, {float(1), "1.0"}, {float(1e20), "1e+20"},
		{str("a'b"), `"a'b"`}, {Tuple(Int(1), str("x")), "(1, 'x')"}, {Tuple(Int(1)), "(1,)"},
		{Set(), "frozenset()"}, {Set(Int(1)), "frozenset({1})"}, {Set(Int(2), Int(1)), "frozenset({2, 1})"}, {Map(Entry{Int(1), Null}), "{1: None}"},
		{Rec("s0", Map(e("k", Int(1)))), "{'k': 1}"}, {Tuple(str(`a"'`)), `('a"\'',)`}, {LeftOut, "left out"},
	}
	for _, c := range cases {
		if got := PythonRepr(c.v); got != c.want {
			t.Errorf("PythonRepr(%v) = %s, want %s", c.v, got, c.want)
		}
	}
}

func TestPythonStrWritesAValueAsCsdfbmcWritesItInAnEventAsTaken(t *testing.T) {
	testCases := map[string]struct {
		V    *Value
		Want string
	}{
		"an integer":         {V: Int(3), Want: "3"},
		"a string":           {V: str("cola"), Want: "cola"},
		"a truth value":      {V: Bool(true), Want: "True"},
		"null":               {V: Null, Want: "None"},
		"a whole float":      {V: float(1), Want: "1.0"},
		"a large float":      {V: float(1e16), Want: "1e+16"},
		"a small float":      {V: float(1e-5), Want: "1e-05"},
		"a float of a point": {V: float(0.0001), Want: "0.0001"},
		"a float of digits":  {V: float(123456.5), Want: "123456.5"},
		"a tuple":            {V: Tuple(Int(1), str("a")), Want: "[1, 'a']"},
		"a set":              {V: Set(Int(2), Int(1)), Want: "[1, 2]"},
		"a map":              {V: Map(e("a", Int(1))), Want: "{'a': 1}"},
		"a quote in a tuple": {V: Tuple(str("it's")), Want: `["it's"]`},
		"a value left out":   {V: Tuple(LeftOut), Want: "[{'left_out': True}]"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := PythonStr(tc.V)

			// Assert
			if got != tc.Want {
				t.Errorf("want %s, got %s", tc.Want, got)
			}
		})
	}
}

func TestPythonStrWritesAMapInTheOrderItWasBuiltAndARecAsCsdfbmcEncodesIt(t *testing.T) {
	tests := map[string]struct {
		v    *Value
		want string
	}{
		"a map": {v: Map(e("b", Int(1)), e("a", Int(2))), want: `{'b': 1, 'a': 2}`},
		"a rec": {v: Rec("open", Map(e("n", Int(1)))), want: `{'at': 'open', 'fields': {'n': 1}}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := PythonStr(tc.v)

			// Assert
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestPythonEncodedReprAndPythonListWriteValuesAsCsdfbmcNamesThemInAMessage(t *testing.T) {
	// Execute
	got := []string{PythonEncodedRepr(str("x")), PythonEncodedRepr(Tuple(Int(1), str("a"))), PythonList([]*Value{Int(1), str("a")})}

	// Assert
	want := []string{"'x'", "[1, 'a']", "[1, 'a']"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
