package value

import "math/big"

// IsNumber says whether v is an int, a float or a truth value, which
// Python takes for a number.
func IsNumber(v *Value) bool {
	switch v.kind {
	case KindInt, KindFloat, KindBool:
		return true
	}
	return false
}

// AsBigFloat is the number v exactly, a truth value as 0 or 1.
func AsBigFloat(v *Value) *big.Float {
	must(v, "AsBigFloat", KindInt, KindFloat, KindBool)
	if v.kind == KindFloat {
		return big.NewFloat(v.Float64())
	}
	return new(big.Float).SetInt(AsBigInt(v))
}

// AsBigInt is the int or truth value v as an integer, a truth value as 0
// or 1.
func AsBigInt(v *Value) *big.Int {
	must(v, "AsBigInt", KindInt, KindBool)
	if v.kind == KindBool {
		return big.NewInt(int64(v.num))
	}
	return v.BigInt()
}

// AsInt is the int v as a Go int, and whether an int holds it.
func AsInt(v *Value) (int, bool) {
	must(v, "AsInt", KindInt)
	b := v.BigInt()
	if !b.IsInt64() || int64(int(b.Int64())) != b.Int64() {
		return 0, false
	}
	return int(b.Int64()), true
}
