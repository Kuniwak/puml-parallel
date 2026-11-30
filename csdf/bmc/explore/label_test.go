package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

func TestShownWritesAValueAsCsdfbmcWritesItInAnEventAsTaken(t *testing.T) {
	testCases := map[string]struct {
		V    *value.Value
		Want string
	}{
		"an integer":         {V: value.Int(3), Want: "3"},
		"a string":           {V: value.String("cola"), Want: "cola"},
		"a truth value":      {V: value.Bool(true), Want: "True"},
		"null":               {V: value.Null, Want: "None"},
		"a whole float":      {V: float(1), Want: "1.0"},
		"a large float":      {V: float(1e16), Want: "1e+16"},
		"a small float":      {V: float(1e-5), Want: "1e-05"},
		"a float of a point": {V: float(0.0001), Want: "0.0001"},
		"a float of digits":  {V: float(123456.5), Want: "123456.5"},
		"a tuple":            {V: value.Tuple(value.Int(1), value.String("a")), Want: "[1, 'a']"},
		"a set":              {V: value.Set(value.Int(2), value.Int(1)), Want: "[1, 2]"},
		"a map":              {V: value.Map(entry("a", value.Int(1))), Want: "{'a': 1}"},
		"a quote in a tuple": {V: value.Tuple(value.String("it's")), Want: `["it's"]`},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := shownValue(tc.V)

			// Assert
			if got != tc.Want {
				t.Errorf("want %s, got %s", tc.Want, got)
			}
		})
	}
}

func float(f float64) *value.Value {
	v, err := value.Float(f)
	if err != nil {
		panic(err)
	}
	return v
}
