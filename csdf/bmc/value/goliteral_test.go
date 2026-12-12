package value

import (
	"math/big"
	"testing"
)

func TestGoLiteralWritesAValueAsTheGoGlueSpellsItsLiteral(t *testing.T) {
	huge, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	cases := []struct {
		v    *Value
		want string
	}{
		{Null, "None"}, {Bool(true), "true"}, {Bool(false), "false"}, {Int(-3), "-3"}, {BigInt(huge), "123456789012345678901234567890"},
		{float(1.5), "1.5"}, {float(2), "2.0"}, {float(1e20), "1e+20"}, {str("a\"b"), `"a\"b"`}, {str("1"), `"1"`},
		{Tuple(), "Tup()"}, {Tuple(Int(1), str("x")), `Tup(1, "x")`}, {Set(Int(2), Int(1)), "SetOf(2, 1)"},
		{Map(Entry{str("k"), Null}, Entry{Int(1), Bool(true)}), `Dict("k", None, 1, true)`},
	}
	for _, c := range cases {
		got, err := GoLiteral(c.v)
		if err != nil {
			t.Errorf("GoLiteral(%v): %v", c.v, err)
			continue
		}
		if got != c.want {
			t.Errorf("GoLiteral(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestGoLiteralRefusesAValueTheGoGlueHasNoLiteralOf(t *testing.T) {
	for _, v := range []*Value{LeftOut, Rec("s0", Map(e("k", Int(1)))), Tuple(LeftOut)} {
		if got, err := GoLiteral(v); err == nil {
			t.Errorf("GoLiteral(%v) = %q, want an error", v, got)
		}
	}
}

func TestParseGoLiteralReadsBackWhatGoLiteralWrites(t *testing.T) {
	huge, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	for _, v := range []*Value{
		Null, Bool(true), Bool(false), Int(-3), BigInt(huge), float(1.5), float(-2), float(1e20), str("a\"b"), str("1"),
		Tuple(), Tuple(Int(1), str("x")), Set(Int(2), Int(1)), Map(Entry{str("k"), Null}, Entry{Int(1), Bool(true)}),
	} {
		text, err := GoLiteral(v)
		if err != nil {
			t.Fatal(err)
		}
		got, name, err := ParseGoLiteral(text)
		if err != nil || name || !Equal(got, v) {
			t.Errorf("ParseGoLiteral(%q) = %v, %t, %v; want %v", text, got, name, err, v)
		}
	}
}

func TestParseGoLiteralTakesABareIdentifierForAName(t *testing.T) {
	for _, text := range []string{"coin", "x1", "True"} {
		if v, name, err := ParseGoLiteral(text); err != nil || !name {
			t.Errorf("ParseGoLiteral(%q) = %v, %t, %v; want a name", text, v, name, err)
		}
	}
}

func TestParseGoLiteralRefusesWhatIsNeitherALiteralNorAName(t *testing.T) {
	for _, text := range []string{"1 +", "f(1)", "'a'", "Tup(x)", "Dict(1)", "-x", "a.b", "2i"} {
		if v, name, err := ParseGoLiteral(text); err == nil {
			t.Errorf("ParseGoLiteral(%q) = %v, %t; want an error", text, v, name)
		}
	}
}
