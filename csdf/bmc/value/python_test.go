package value

import (
	"testing"
)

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

func TestPythonReprWritesAMapInTheOrderItWasBuiltAndARecAsCsdfbmcEncodesIt(t *testing.T) {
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
			got := PythonRepr(tc.v)

			// Assert
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
