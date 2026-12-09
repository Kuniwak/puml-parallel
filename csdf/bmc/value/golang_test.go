package value

import (
	"math"
	"math/big"
	"testing"
)

func TestGoExprWritesAValueAsTheGoCallsThatBuildIt(t *testing.T) {
	huge, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	cases := []struct {
		v    *Value
		want string
	}{
		{Null, "value.Null"}, {LeftOut, "value.LeftOut"}, {Bool(false), "value.Bool(false)"}, {Int(-3), "value.Int(-3)"},
		{BigInt(huge), `value.MustInt("123456789012345678901234567890")`}, {float(1.5), "value.MustFloat(1.5)"}, {float(1e20), "value.MustFloat(1e+20)"},
		{str("a\"\n"), `value.String("a\"\n")`}, {Tuple(), "value.Tuple()"}, {Tuple(Int(1), str("x")), `value.Tuple(value.Int(1), value.String("x"))`},
		{Set(Int(2), Int(1)), "value.Set(value.Int(2), value.Int(1))"},
		{Map(Entry{Int(2), Null}, Entry{Int(1), Bool(true)}), "value.Map(value.Entry{Key: value.Int(2), Val: value.Null}, value.Entry{Key: value.Int(1), Val: value.Bool(true)})"},
		{Rec("s0", Map(e("k", Int(1)))), `value.Rec("s0", value.Map(value.Entry{Key: value.String("k"), Val: value.Int(1)}))`},
		{Instance(Map(), []string{"a"}, []string{"a", "b"}), `value.Instance(value.Map(), []string{"a"}, []string{"a", "b"})`},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			if got := GoExpr(c.v); got != c.want {
				t.Errorf("GoExpr(%v) = %s, want %s", c.v, got, c.want)
			}
		})
	}
}

func TestMustIntAndMustFloatAreTheValuesOfTheirTexts(t *testing.T) {
	huge, _ := new(big.Int).SetString("-123456789012345678901234567890", 10)
	if got := MustInt("-123456789012345678901234567890"); !Equal(got, BigInt(huge)) {
		t.Errorf("MustInt() = %v, want %v", got, BigInt(huge))
	}
	if got := MustFloat(0.25); !Equal(got, float(0.25)) {
		t.Errorf("MustFloat() = %v, want 0.25", got)
	}
}

func TestMustIntAndMustFloatPanicOfNoValue(t *testing.T) {
	for name, f := range map[string]func(){"MustInt": func() { MustInt("1x") }, "MustFloat": func() { MustFloat(math.Inf(1)) }} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			f()
		})
	}
}

func TestGoStringsIsNeverNil(t *testing.T) {
	for _, c := range []struct {
		ss   []string
		want string
	}{{nil, "[]string{}"}, {[]string{"a", "b\""}, `[]string{"a", "b\""}`}} {
		t.Run(c.want, func(t *testing.T) {
			if got := GoStrings(c.ss); got != c.want {
				t.Errorf("GoStrings(%q) = %s, want %s", c.ss, got, c.want)
			}
		})
	}
}
