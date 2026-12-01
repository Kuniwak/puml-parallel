package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
)

func TestUpdatesMakeNewMaps(t *testing.T) {
	r := Dict(Str("n"), Int(1), Str("s"), Str("x"))
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"With replaces a field", With(r, Str("n"), Int(2)), Dict(Str("n"), Int(2), Str("s"), Str("x"))},
		{"With adds a key, the last of a key winning", With(r, Str("m"), Int(0), Str("m"), Int(3)), Dict(Str("n"), Int(1), Str("s"), Str("x"), Str("m"), Int(3))},
		{"With of an instance is a map of its fields", With(value.Rec("s0", r), Str("n"), Int(2)), Dict(Str("n"), Int(2), Str("s"), Str("x"))},
		{"Merge, the right winning", Merge(r, Dict(Str("n"), Int(5), Str("k"), True)), Dict(Str("n"), Int(5), Str("s"), Str("x"), Str("k"), True)},
		{"Without", Without(r, Str("n")), Dict(Str("s"), Str("x"))},
		{"Without a key it has not", Without(r, Str("z")), r},
		{"DictOf", DictOf(Tup(Int(1), Int(2)), func(x *value.Value) (*value.Value, *value.Value) { return x, Mul(x, x) }), Dict(Int(1), Int(1), Int(2), Int(4))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
	for name, f := range map[string]func(){
		"With of an odd number of values": func() { With(r, Str("n")) },
		"With of a tuple":                 func() { With(Tup(), Str("n"), Int(1)) },
		"Merge of a set":                  func() { Merge(r, SetOf()) },
	} {
		if err := raised(f); !IsKind(err, TypeError) {
			t.Errorf("%s raised %v, want a TypeError", name, err)
		}
	}
}
