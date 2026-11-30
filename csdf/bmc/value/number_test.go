package value

import (
	"math/big"
	"testing"
)

func TestNumbersReadAsPythonReadsThem(t *testing.T) {
	cases := []struct {
		name  string
		v     *Value
		float float64
	}{
		{"an int", Int(-3), -3},
		{"a float", float(1.5), 1.5},
		{"true", Bool(true), 1},
		{"false", Bool(false), 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !IsNumber(c.v) {
				t.Errorf("IsNumber(%v) = false", c.v)
			}
			if got, _ := AsBigFloat(c.v).Float64(); got != c.float {
				t.Errorf("AsBigFloat(%v) = %v, want %v", c.v, got, c.float)
			}
		})
	}
	for _, v := range []*Value{Null, str("1"), Tuple()} {
		if IsNumber(v) {
			t.Errorf("IsNumber(%v) = true", v)
		}
	}
}

func TestAsBigIntReadsATruthValueAsAnInt(t *testing.T) {
	cases := []struct {
		v    *Value
		want int64
	}{{Int(7), 7}, {Bool(true), 1}, {Bool(false), 0}}
	for _, c := range cases {
		if got := AsBigInt(c.v); got.Cmp(big.NewInt(c.want)) != 0 {
			t.Errorf("AsBigInt(%v) = %v, want %d", c.v, got, c.want)
		}
	}
}

func TestAsIntSaysWhetherAGoIntHoldsAnInt(t *testing.T) {
	cases := []struct {
		v      *Value
		want   int
		wantOK bool
	}{{Int(-2), -2, true}, {BigInt(bigText(t, "123456789012345678901234567890")), 0, false}}
	for _, c := range cases {
		if got, ok := AsInt(c.v); got != c.want || ok != c.wantOK {
			t.Errorf("AsInt(%v) = %d, %v, want %d, %v", c.v, got, ok, c.want, c.wantOK)
		}
	}
}
