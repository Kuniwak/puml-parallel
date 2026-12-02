package spec

import (
	"math/big"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
)

func TestArithmeticIsPythons(t *testing.T) {
	huge, _ := new(big.Int).SetString("9223372036854775808", 10)
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"Add of ints", Add(Int(1), Int(2)), Int(3)},
		{"Add past an int64", Add(Int(9223372036854775807), Int(1)), value.BigInt(huge)},
		{"Add of an int and a float", Add(Int(1), Float(0.5)), Float(1.5)},
		{"Add of a truth value as an int", Add(True, Int(1)), Int(2)},
		{"Add of strings", Add(Str("a"), Str("b")), Str("ab")},
		{"Add of tuples", Add(Tup(Int(1)), Tup(Int(2))), Tup(Int(1), Int(2))},
		{"Sub", Sub(Int(1), Int(3)), Int(-2)},
		{"Mul", Mul(Int(3), Int(-4)), Int(-12)},
		{"Mul of floats", Mul(Float(1.5), Int(2)), Float(3)},
		{"Div of ints is a float", Div(Int(7), Int(2)), Float(3.5)},
		{"FloorDiv rounds down", FloorDiv(Int(-7), Int(2)), Int(-4)},
		{"FloorDiv of positives", FloorDiv(Int(7), Int(2)), Int(3)},
		{"FloorDiv of floats", FloorDiv(Float(7.5), Int(2)), Float(3)},
		{"Mod takes the sign of the divisor", Mod(Int(-7), Int(2)), Int(1)},
		{"Mod by a negative", Mod(Int(7), Int(-2)), Int(-1)},
		{"Mod of floats", Mod(Float(-7.5), Int(2)), Float(0.5)},
		{"Neg", Neg(Int(3)), Int(-3)},
		{"Neg of zero is unsigned", Neg(Float(0)), Float(0)},
		{"Abs", Abs(Int(-3)), Int(3)},
		{"Abs of a float", Abs(Float(-1.5)), Float(1.5)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestArithmeticRaisesWhatPythonRaises(t *testing.T) {
	cases := []struct {
		name string
		f    func()
		want Kind
	}{
		{"Add of an int and a string", func() { Add(Int(1), Str("a")) }, TypeError},
		{"Sub of strings", func() { Sub(Str("a"), Str("b")) }, TypeError},
		{"Div by zero", func() { Div(Int(1), Int(0)) }, ValueError},
		{"FloorDiv by zero", func() { FloorDiv(Int(1), Int(0)) }, ValueError},
		{"Mod by zero", func() { Mod(Int(1), Float(0)) }, ValueError},
		{"Neg of null", func() { Neg(None) }, TypeError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := raised(c.f); !IsKind(err, c.want) {
				t.Errorf("raised %v, want a %v", err, c.want)
			}
		})
	}
}
