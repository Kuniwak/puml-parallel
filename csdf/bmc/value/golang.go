package value

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// GoExpr is a Go expression of v, of the calls of this package (imported
// as value) that build it: how generated code writes a value as code
// rather than decoding it at run time. A set and a map are built in the
// order v was built (Members, InOrder).
func GoExpr(v *Value) string {
	switch v.Kind() {
	case KindNull:
		return "value.Null"
	case KindLeftOut:
		return "value.LeftOut"
	case KindBool:
		return "value.Bool(" + strconv.FormatBool(v.Truth()) + ")"
	case KindInt:
		if i := v.BigInt(); i.IsInt64() {
			return "value.Int(" + i.String() + ")"
		}
		return "value.MustInt(" + strconv.Quote(v.BigInt().String()) + ")"
	case KindFloat:
		return "value.MustFloat(" + strconv.FormatFloat(v.Float64(), 'g', -1, 64) + ")"
	case KindString:
		return "value.String(" + strconv.Quote(v.Str()) + ")"
	case KindTuple:
		return "value.Tuple(" + joined(v.elems, GoExpr) + ")"
	case KindSet:
		return "value.Set(" + joined(slices.Collect(v.Members()), GoExpr) + ")"
	case KindMap:
		var parts []string
		for k, x := range v.InOrder() {
			parts = append(parts, "value.Entry{Key: "+GoExpr(k)+", Val: "+GoExpr(x)+"}")
		}
		return "value.Map(" + strings.Join(parts, ", ") + ")"
	case KindRec:
		return "value.Rec(" + strconv.Quote(v.State()) + ", " + GoExpr(v.Fields()) + ")"
	case KindInstance:
		at, views := v.Views()
		return "value.Instance(" + GoExpr(v.Fields()) + ", " + GoStrings(at) + ", " + GoStrings(views) + ")"
	}
	panic(fmt.Sprintf("value.GoExpr: no value of the kind %v", v.Kind()))
}

// GoStrings is a Go expression of the slice ss, never nil: []string{} of
// none.
func GoStrings(ss []string) string {
	quoted := make([]string, len(ss))
	for i, s := range ss {
		quoted[i] = strconv.Quote(s)
	}
	return "[]string{" + strings.Join(quoted, ", ") + "}"
}

// MustInt is the integer of the decimal text s, for GoExpr of an integer
// beyond an int64; it panics of a text of no integer.
func MustInt(s string) *Value {
	i, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic(fmt.Sprintf("value.MustInt: %q is no integer", s))
	}
	return BigInt(i)
}

// MustFloat is Float of f, for GoExpr of a float; it panics of no value.
func MustFloat(f float64) *Value {
	v, err := Float(f)
	if err != nil {
		panic(err)
	}
	return v
}
