package pyjson

import (
	"math"
	"math/big"
	"unicode"
)

// GetItem is container[key] as Python evaluates it, its errors Python's.
func GetItem(container, key Value) (Value, error) {
	switch c := container.(type) {
	case *Object:
		if k, ok := key.(string); ok {
			if v, ok := c.Get(k); ok {
				return v, nil
			}
		}
		return nil, &Error{Type: "KeyError", Msg: Repr(key)}
	case List:
		return index(c, key, "list")
	case Tuple:
		return index(c, key, "tuple")
	case string:
		n, ok := key.(*big.Int)
		if !ok {
			return nil, Errorf("TypeError", "string indices must be integers, not '%s'", TypeName(key))
		}
		rs := []rune(c)
		i, ok := position(n, len(rs))
		if !ok {
			return nil, Errorf("IndexError", "string index out of range")
		}
		return string(rs[i]), nil
	case *Map:
		for _, e := range c.Entries {
			if KindKey(e.Key) == KindKey(key) {
				return e.Value, nil
			}
		}
		return nil, &Error{Type: "KeyError", Msg: Repr(key)}
	}
	return nil, Errorf("TypeError", "'%s' object is not subscriptable", TypeName(container))
}

func index(xs []Value, key Value, kind string) (Value, error) {
	n, ok := key.(*big.Int)
	if !ok {
		return nil, Errorf("TypeError", "%s indices must be integers or slices, not %s", kind, TypeName(key))
	}
	i, ok := position(n, len(xs))
	if !ok {
		return nil, Errorf("IndexError", "%s index out of range", kind)
	}
	return xs[i], nil
}

func position(n *big.Int, length int) (int, bool) {
	if !n.IsInt64() {
		return 0, false
	}
	i := n.Int64()
	if i < 0 {
		i += int64(length)
	}
	if i < 0 || i >= int64(length) {
		return 0, false
	}
	return int(i), true
}

// Len is len(v) as Python evaluates it.
func Len(v Value) (int, error) {
	switch x := v.(type) {
	case List:
		return len(x), nil
	case Tuple:
		return len(x), nil
	case string:
		return len([]rune(x)), nil
	case *Object:
		return x.Len(), nil
	case *Map:
		return len(x.Entries), nil
	case *Instance:
		return len(x.Entries), nil
	case *Set:
		return len(x.Items), nil
	}
	return 0, Errorf("TypeError", "object of type '%s' has no len()", TypeName(v))
}

// Iter is the items of iterating v as Python does: a string's
// characters, a dict's or a map's keys.
func Iter(v Value) ([]Value, error) {
	switch x := v.(type) {
	case List:
		return x, nil
	case Tuple:
		return x, nil
	case string:
		out := []Value{}
		for _, r := range x {
			out = append(out, string(r))
		}
		return out, nil
	case *Object:
		out := []Value{}
		for _, k := range x.keys {
			out = append(out, k)
		}
		return out, nil
	case *Map:
		return mapKeys(x.Entries), nil
	case *Instance:
		return mapKeys(x.Entries), nil
	case *Set:
		return x.Items, nil
	}
	return nil, Errorf("TypeError", "'%s' object is not iterable", TypeName(v))
}

func mapKeys(entries []Entry) []Value {
	out := []Value{}
	for _, e := range entries {
		out = append(out, e.Key)
	}
	return out
}

// Str is str(v): a string itself, any other value its repr.
func Str(v Value) string {
	if s, ok := v.(string); ok {
		return s
	}
	return Repr(v)
}

// Equal is a == b as Python compares two values of JSON: an integer
// equals a float of its value, and a truth value equals 1 or 0.
func Equal(a, b Value) bool {
	na, oka := number(a)
	nb, okb := number(b)
	if oka || okb {
		return oka && okb && na.Cmp(nb) == 0
	}
	switch x := a.(type) {
	case nil:
		return b == nil
	case string:
		y, ok := b.(string)
		return ok && x == y
	case List:
		y, ok := b.(List)
		return ok && equalSeq(x, y)
	case *Object:
		y, ok := b.(*Object)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for _, k := range x.keys {
			w, ok := y.values[k]
			if !ok || !Equal(x.values[k], w) {
				return false
			}
		}
		return true
	}
	return false
}

func equalSeq(a, b []Value) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}

func number(v Value) (*big.Float, bool) {
	switch x := v.(type) {
	case bool:
		if x {
			return big.NewFloat(1), true
		}
		return big.NewFloat(0), true
	case *big.Int:
		return new(big.Float).SetInt(x), true
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, false
		}
		return big.NewFloat(x), true
	}
	return nil, false
}

// IsSpace is str.isspace of the character r.
func IsSpace(r rune) bool { return unicode.IsSpace(r) || 0x1c <= r && r <= 0x1f }

// IsAlpha is str.isalpha of the character r.
func IsAlpha(r rune) bool { return unicode.IsLetter(r) }

// IsAlnum is str.isalnum of the character r.
func IsAlnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

// IsDigit is str.isdigit of the character r: a decimal digit, or a digit
// of another form, such as a superscript or a circled one.
func IsDigit(r rune) bool {
	if unicode.IsDigit(r) {
		return true
	}
	for _, rg := range otherDigits {
		if rg[0] <= r && r <= rg[1] {
			return true
		}
	}
	return false
}

// otherDigits are the characters of Numeric_Type Digit, which isdigit
// holds and int does not read.
var otherDigits = [][2]rune{
	{0xb2, 0xb3}, {0xb9, 0xb9}, {0x1369, 0x1371}, {0x19da, 0x19da}, {0x2070, 0x2070}, {0x2074, 0x2079},
	{0x2080, 0x2089}, {0x2460, 0x2468}, {0x2474, 0x247c}, {0x2488, 0x2490}, {0x24ea, 0x24ea}, {0x24f5, 0x24fd},
	{0x24ff, 0x24ff}, {0x2776, 0x277e}, {0x2780, 0x2788}, {0x278a, 0x2792}, {0x10a40, 0x10a43},
	{0x10e60, 0x10e68}, {0x11052, 0x1105a}, {0x1f100, 0x1f10a},
}

// IsDigits is str.isdigit of s: not empty, each character a digit.
func IsDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !IsDigit(r) {
			return false
		}
	}
	return true
}

// ParseInt is int(s) of s, digits by IsDigits.
func ParseInt(s string) (*big.Int, error) {
	n := new(big.Int)
	ten := big.NewInt(10)
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return nil, Errorf("ValueError", "invalid literal for int() with base 10: %s", StrRepr(s))
		}
		d := r
		for unicode.IsDigit(d - 1) {
			d--
		}
		n.Mul(n, ten)
		n.Add(n, big.NewInt(int64((r-d)%10)))
	}
	return n, nil
}
