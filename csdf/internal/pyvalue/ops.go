package pyvalue

import (
	"math"
	"math/big"

	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyunicode"
)

// Add is x op y, op + or +=, of two strings or two lists, as Python adds
// them; another pair is the TypeError Python raises.
func Add(x, y any, op string) (any, error) {
	switch a := x.(type) {
	case string:
		if b, ok := y.(string); ok {
			return a + b, nil
		}
		return nil, TypeError(`can only concatenate str (not "%s") to str`, TypeName(y))
	case List:
		if b, ok := y.(List); ok {
			return append(append(List{}, a...), b...), nil
		}
		return nil, TypeError(`can only concatenate list (not "%s") to list`, TypeName(y))
	}
	return nil, TypeError("unsupported operand type(s) for %s: '%s' and '%s'", op, TypeName(x), TypeName(y))
}

// SliceFrom is v[start:] of a list or a string, start not negative, the
// items of a string its characters.
func SliceFrom(v any, start int) ([]any, error) {
	var xs []any
	switch x := v.(type) {
	case List:
		xs = x
	case string:
		xs, _ = Items(x)
	default:
		return nil, TypeError("'%s' object is not subscriptable", TypeName(v))
	}
	if start >= len(xs) {
		return nil, nil
	}
	return xs[start:], nil
}

// Index is v[i] of an integer index, negative from the end, as Python
// reads it.
func Index(v any, i Int) (any, error) {
	var xs []any
	var what string
	switch x := v.(type) {
	case List:
		xs, what = x, "list"
	case string:
		xs, _ = Items(x)
		what = "string"
	case *Object:
		return nil, &Error{Class: "KeyError", Msg: Repr(i)}
	default:
		return nil, TypeError("'%s' object is not subscriptable", TypeName(v))
	}
	k, ok := i.Small()
	if ok && k < 0 {
		k += len(xs)
	}
	if !ok || k < 0 || k >= len(xs) {
		return nil, &Error{Class: "IndexError", Msg: what + " index out of range"}
	}
	return xs[k], nil
}

// Subscript is params[hole], as Python reads it of a list, a string or a
// dict.
func Subscript(params, hole any) (any, error) {
	switch params.(type) {
	case List:
		switch h := hole.(type) {
		case Int:
			return Index(params, h)
		case bool:
			if h {
				return Index(params, IntOf(1))
			}
			return Index(params, IntOf(0))
		}
		return nil, TypeError("list indices must be integers or slices, not %s", TypeName(hole))
	case *Object:
		if k, ok := hole.(string); ok {
			return Item(params, k)
		}
		return nil, &Error{Class: "KeyError", Msg: Repr(hole)}
	case string:
		if h, ok := hole.(Int); ok {
			return Index(params, h)
		}
	}
	return nil, TypeError("'%s' object is not subscriptable", TypeName(params))
}

// Ldexp is math.ldexp of Python, sig · 2^exp, sig converted to a float
// first, an OverflowError as Python raises it.
func Ldexp(sig, exp *big.Int) (float64, error) {
	f, _ := new(big.Float).SetInt(sig).Float64()
	if math.IsInf(f, 0) {
		return 0, &Error{Class: "OverflowError", Msg: "int too large to convert to float"}
	}
	if f == 0 {
		return 0, nil
	}
	const bound = 1 << 20
	e := bound
	if exp.IsInt64() && exp.Int64() < bound && exp.Int64() > -bound {
		e = int(exp.Int64())
	} else if exp.Sign() < 0 {
		e = -bound
	}
	r := math.Ldexp(f, e)
	if math.IsInf(r, 0) {
		return 0, &Error{Class: "OverflowError", Msg: "math range error"}
	}
	return r, nil
}

// ParseInt is int(s) of a string of decimal digits, as Python reads it;
// another character is the ValueError Python raises.
func ParseInt(s string) (*big.Int, error) {
	n := new(big.Int)
	for _, r := range s {
		d, ok := pyunicode.Decimal(r)
		if !ok {
			return nil, ValueError("invalid literal for int() with base 10: %s", StrRepr(s))
		}
		n.Mul(n, big.NewInt(10)).Add(n, big.NewInt(int64(d)))
	}
	return n, nil
}

// OnlyKey is the key and the value of form, an object of one key, as the
// glues read a form or a term; another value is a ValueError.
func OnlyKey(form any) (forms.Key, any, error) {
	if o, ok := form.(*Object); ok && len(o.Keys) == 1 {
		return forms.Key(o.Keys[0]), o.Vals[0], nil
	}
	return "", nil, ValueError("a form or a term is an object of one key, not %s", Repr(form))
}

// ArgList is args, the arguments of a construct, a list; another value is
// a ValueError.
func ArgList(args any) (List, error) {
	if xs, ok := args.(List); ok {
		return xs, nil
	}
	return nil, ValueError("the arguments of a construct are a list, not %s", Repr(args))
}
