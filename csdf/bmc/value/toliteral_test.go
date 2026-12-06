package value

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

func TestToLiteralIsTheLiteralFromLiteralReads(t *testing.T) {
	for name, v := range map[string]*Value{
		"an integer": Int(-3),
		"a float":    float(1),
		"a fraction": float(0.5),
		"a truth":    Bool(false),
		"a string":   str("a\"b"),
		"a tuple":    Tuple(Int(1), str("a")),
		"a map":      Map(e("y", Tuple(Int(2))), e("x", Bool(true))),
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			text, err := ToLiteral(v)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			back, err := FromLiteral(clause.Lit{Text: text})
			if err != nil {
				t.Fatalf("FromLiteral(%s): %v", text, err)
			}
			if !Equal(back, v) {
				t.Errorf("ToLiteral(%v) = %s, read back as %v", v, text, back)
			}
		})
	}
}

func TestToLiteralRefusesAValueNoLiteralWrites(t *testing.T) {
	for name, v := range map[string]*Value{
		"null":                Null,
		"a set":               Set(Int(1)),
		"a map keyed by ints": Map(Entry{Key: Int(1), Val: Int(2)}),
		"a tuple of a set":    Tuple(Set(Int(1))),
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			text, err := ToLiteral(v)

			// Assert
			if err == nil {
				t.Errorf("ToLiteral(%v) = %s, want an error", v, text)
			}
		})
	}
}
