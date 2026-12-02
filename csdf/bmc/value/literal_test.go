package value

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/clause"
)

func TestFromLiteralReadsAnArrayAsATupleAndAnObjectAsAMapOfStrings(t *testing.T) {
	testCases := map[string]struct {
		Text string
		Want *Value
	}{
		"an integer":  {Text: "1", Want: Int(1)},
		"a float":     {Text: "1.0", Want: float(1)},
		"an exponent": {Text: "1e3", Want: float(1000)},
		"a truth":     {Text: "true", Want: Bool(true)},
		"a string":    {Text: `"a"`, Want: str("a")},
		"an array":    {Text: `[1,"a"]`, Want: Tuple(Int(1), str("a"))},
		"an object":   {Text: `{"x":[2]}`, Want: Map(e("x", Tuple(Int(2))))},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := FromLiteral(clause.Lit{Text: tc.Text})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !Equal(got, tc.Want) {
				t.Errorf("want %v, got %v", tc.Want, got)
			}
		})
	}
}
