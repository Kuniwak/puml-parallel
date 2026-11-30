package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

func float(f float64) *value.Value {
	v, err := value.Float(f)
	if err != nil {
		panic(err)
	}
	return v
}

func TestLiteralValueReadsAnArrayAsATupleAndAnObjectAsAMapOfStrings(t *testing.T) {
	testCases := map[string]struct {
		Text string
		Want *value.Value
	}{
		"an integer":  {Text: "1", Want: value.Int(1)},
		"a float":     {Text: "1.0", Want: float(1)},
		"an exponent": {Text: "1e3", Want: float(1000)},
		"a truth":     {Text: "true", Want: value.Bool(true)},
		"a string":    {Text: `"a"`, Want: value.String("a")},
		"an array":    {Text: `[1,"a"]`, Want: value.Tuple(value.Int(1), value.String("a"))},
		"an object":   {Text: `{"x":[2]}`, Want: value.Map(value.Entry{Key: value.String("x"), Val: value.Tuple(value.Int(2))})},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := literalValue(tc.Text)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !value.Equal(got, tc.Want) {
				t.Errorf("want %v, got %v", tc.Want, got)
			}
		})
	}
}
