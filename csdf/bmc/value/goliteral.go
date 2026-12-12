package value

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// GoLiteral is v as the Go glue spells a literal of it
// (docs/GO_GLUE.md, Literals and constructors): an integer, a float, a
// string and a truth value as Go writes their literals, a float always
// with a point or an exponent; null None; a tuple, a set and a map by the
// constructors Tup, SetOf and Dict of csdf/bmc/spec, a set and a map in
// the order v was built. A value of no such literal, a rec, an instance
// or a value left out, is an error.
func GoLiteral(v *Value) (string, error) {
	switch v.Kind() {
	case KindNull:
		return "None", nil
	case KindBool:
		return strconv.FormatBool(v.Truth()), nil
	case KindInt:
		return v.BigInt().String(), nil
	case KindFloat:
		s := strconv.FormatFloat(v.Float64(), 'g', -1, 64)
		if !strings.ContainsAny(s, ".e") {
			s += ".0"
		}
		return s, nil
	case KindString:
		return strconv.Quote(v.Str()), nil
	case KindTuple:
		return goCall("Tup", v.elems)
	case KindSet:
		return goCall("SetOf", slices.Collect(v.Members()))
	case KindMap:
		var kvs []*Value
		for k, x := range v.InOrder() {
			kvs = append(kvs, k, x)
		}
		return goCall("Dict", kvs)
	}
	return "", fmt.Errorf("value.GoLiteral: the Go glue has no literal of a %v", v.Kind())
}

// goCall is the call of the constructor name of the literals of args.
func goCall(name string, args []*Value) (string, error) {
	texts := make([]string, len(args))
	for i, a := range args {
		t, err := GoLiteral(a)
		if err != nil {
			return "", err
		}
		texts[i] = t
	}
	return name + "(" + strings.Join(texts, ", ") + ")", nil
}
