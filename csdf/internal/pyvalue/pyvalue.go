// Package pyvalue holds the values a glue reads and writes as Python's
// json module reads and writes them, and prints them as Python does, so
// that a Go glue answers what a Python glue answers byte for byte.
package pyvalue

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The values: nil (None), bool, Int, float64, string, List, *Object, and
// the values of the tagged encoding a request's literals are read as
// (Tuple, Set, Mapping, Instance).
type (
	// Int is an integer of any size.
	Int struct{ N *big.Int }
	// List is a JSON array.
	List []any
	// Object is a JSON object, its keys in the order first written.
	Object struct {
		Keys []string
		Vals []any
	}
	Tuple   []any
	Set     []any
	Mapping struct{ Keys, Vals []any }
	// Instance is an instance of a family: the map of its fields and the
	// views it is at.
	Instance struct {
		fields Mapping
		at     []string
	}
)

// Fields is the map of the fields of i, which Python reads it as.
func (i Instance) Fields() Mapping { return i.fields }

func IntOf(i int) Int { return Int{big.NewInt(int64(i))} }

// Small is i as an int, ok false when it does not fit.
func (i Int) Small() (int, bool) {
	if !i.N.IsInt64() || i.N.Int64() > math.MaxInt32 || i.N.Int64() < math.MinInt32 {
		return 0, false
	}
	return int(i.N.Int64()), true
}

func Obj(kv ...any) *Object {
	o := &Object{}
	for k := 0; k < len(kv); k += 2 {
		o.Set(kv[k].(string), kv[k+1])
	}
	return o
}

// Set puts value at key: a key written again keeps its place and takes
// the value written last.
func (o *Object) Set(key string, value any) {
	if k := slices.Index(o.Keys, key); k >= 0 {
		o.Vals[k] = value
		return
	}
	o.Keys = append(o.Keys, key)
	o.Vals = append(o.Vals, value)
}

func (o *Object) Get(key string) (any, bool) {
	if k := slices.Index(o.Keys, key); k >= 0 {
		return o.Vals[k], true
	}
	return nil, false
}

// Error is an exception of Python: its class and its message.
type Error struct{ Class, Msg string }

func (e *Error) Error() string { return e.Msg }

func ValueError(format string, args ...any) error {
	return &Error{"ValueError", fmt.Sprintf(format, args...)}
}

func TypeError(format string, args ...any) error {
	return &Error{"TypeError", fmt.Sprintf(format, args...)}
}

// TypeName is the name of the Python type of v.
func TypeName(v any) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case Int:
		return "int"
	case float64:
		return "float"
	case string:
		return "str"
	case List:
		return "list"
	case *Object:
		return "dict"
	case Tuple:
		return "tuple"
	case Set:
		return "FrozenSet"
	case Mapping:
		return "FrozenMap"
	case Instance:
		return "Instance"
	}
	return fmt.Sprintf("%T", v)
}

// Item is v[key], as Python reads it of a string key.
func Item(v any, key string) (any, error) {
	switch v := v.(type) {
	case *Object:
		if x, ok := v.Get(key); ok {
			return x, nil
		}
		return nil, &Error{"KeyError", Repr(key)}
	case List:
		return nil, TypeError("list indices must be integers or slices, not str")
	case string:
		return nil, TypeError("string indices must be integers, not 'str'")
	}
	return nil, TypeError("'%s' object is not subscriptable", TypeName(v))
}

// ItemOf is Item of each of vs at key, in order: [v[key] for v in vs].
func ItemOf(vs []any, key string) ([]any, error) {
	out := make([]any, len(vs))
	for i, v := range vs {
		x, err := Item(v, key)
		if err != nil {
			return nil, err
		}
		out[i] = x
	}
	return out, nil
}

// Length is len(v).
func Length(v any) (int, error) {
	switch v := v.(type) {
	case List:
		return len(v), nil
	case *Object:
		return len(v.Keys), nil
	case string:
		return utf8.RuneCountInString(v), nil
	}
	return 0, TypeError("object of type '%s' has no len()", TypeName(v))
}

// Items is what iterating v gives: a list's items, a string's
// characters, an object's keys.
func Items(v any) ([]any, error) {
	switch v := v.(type) {
	case List:
		return v, nil
	case *Object:
		out := make([]any, len(v.Keys))
		for k, key := range v.Keys {
			out[k] = key
		}
		return out, nil
	case string:
		var out []any
		for _, r := range v {
			out = append(out, string(r))
		}
		return out, nil
	}
	return nil, TypeError("'%s' object is not iterable", TypeName(v))
}

// Hashable says whether v may key a dict, the error Python gives if not.
func Hashable(v any) error {
	switch v.(type) {
	case List, *Object:
		return TypeError("cannot use '%s' as a dict key (unhashable type: '%s')", TypeName(v), TypeName(v))
	}
	return nil
}

// Equal is Python's ==: a truth value, an integer and a float are equal
// when their numbers are.
func Equal(a, b any) bool {
	if x, ok := number(a); ok {
		y, ok := number(b)
		return ok && x.Cmp(y) == 0
	}
	switch a := a.(type) {
	case nil:
		return b == nil
	case string:
		b, ok := b.(string)
		return ok && a == b
	case List:
		b, ok := b.(List)
		return ok && slices.EqualFunc(a, b, Equal)
	case *Object:
		b, ok := b.(*Object)
		if !ok || len(a.Keys) != len(b.Keys) {
			return false
		}
		for k, key := range a.Keys {
			y, ok := b.Get(key)
			if !ok || !Equal(a.Vals[k], y) {
				return false
			}
		}
		return true
	}
	return false
}

// number is a bool, an Int or a finite float64 as an exact number.
func number(v any) (*big.Float, bool) {
	switch v := v.(type) {
	case bool:
		if v {
			return big.NewFloat(1), true
		}
		return big.NewFloat(0), true
	case Int:
		return new(big.Float).SetInt(v.N), true
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, false
		}
		return big.NewFloat(v), true
	}
	return nil, false
}

// floatRepr is repr of a float.
func floatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, exp, _ := strings.Cut(e, "e")
	x, _ := strconv.Atoi(exp)
	if x < -4 || x >= 16 {
		sign := "+"
		if x < 0 {
			sign, x = "-", -x
		}
		return fmt.Sprintf("%se%s%02d", mant, sign, x)
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// StrRepr is repr of a string.
func StrRepr(s string) string {
	quote := '\''
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		quote = '"'
	}
	var b strings.Builder
	b.WriteRune(quote)
	for _, r := range s {
		switch {
		case r == quote || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < ' ' || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x7f || unicode.IsPrint(r):
			b.WriteRune(r)
		case r < 0x100:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
	}
	b.WriteRune(quote)
	return b.String()
}

// Repr is Python's repr of v.
func Repr(v any) string {
	switch v := v.(type) {
	case nil:
		return "None"
	case bool:
		if v {
			return "True"
		}
		return "False"
	case Int:
		return v.N.String()
	case float64:
		return floatRepr(v)
	case string:
		return StrRepr(v)
	case List:
		return "[" + joinRepr(v) + "]"
	case *Object:
		parts := make([]string, len(v.Keys))
		for k, key := range v.Keys {
			parts[k] = StrRepr(key) + ": " + Repr(v.Vals[k])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case Tuple:
		if len(v) == 1 {
			return "(" + Repr(v[0]) + ",)"
		}
		return "(" + joinRepr(v) + ")"
	case Set:
		if len(v) == 0 {
			return "set()"
		}
		return "{" + joinRepr(v) + "}"
	case Mapping:
		parts := make([]string, len(v.Keys))
		for k := range v.Keys {
			parts[k] = Repr(v.Keys[k]) + ": " + Repr(v.Vals[k])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case Instance:
		at := make(List, len(v.at))
		for k, a := range v.at {
			at[k] = a
		}
		return "Instance(" + Repr(v.fields) + ", at=" + Repr(at) + ")"
	}
	return fmt.Sprint(v)
}

func joinRepr(vs []any) string {
	parts := make([]string, len(vs))
	for k, v := range vs {
		parts[k] = Repr(v)
	}
	return strings.Join(parts, ", ")
}

// Str is Python's str of v: a string itself, anything else its repr.
func Str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return Repr(v)
}

// Dumps is json.dumps(v, ensure_ascii=False).
func Dumps(v any) string {
	var b strings.Builder
	writeJSON(&b, v)
	return b.String()
}

func writeJSON(b *strings.Builder, v any) {
	switch v := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case Int:
		b.WriteString(v.N.String())
	case float64:
		switch {
		case math.IsNaN(v):
			b.WriteString("NaN")
		case math.IsInf(v, 1):
			b.WriteString("Infinity")
		case math.IsInf(v, -1):
			b.WriteString("-Infinity")
		default:
			b.WriteString(floatRepr(v))
		}
	case string:
		writeJSONString(b, v)
	case List:
		b.WriteByte('[')
		for k, x := range v {
			if k > 0 {
				b.WriteString(", ")
			}
			writeJSON(b, x)
		}
		b.WriteByte(']')
	case *Object:
		b.WriteByte('{')
		for k, key := range v.Keys {
			if k > 0 {
				b.WriteString(", ")
			}
			writeJSONString(b, key)
			b.WriteString(": ")
			writeJSON(b, v.Vals[k])
		}
		b.WriteByte('}')
	default:
		panic(fmt.Sprintf("pyvalue: %T is no JSON", v))
	}
}

func writeJSONString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < ' ' {
				fmt.Fprintf(b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

// The tagged encoding (csdfbmc.protocol.from_wire and to_wire).

var tags = []string{"tuple", "set", "map"}

// FromWire is the value wire encodes.
func FromWire(wire any) (any, error) {
	switch w := wire.(type) {
	case nil, bool, Int, string:
		return w, nil
	case float64:
		if !math.IsNaN(w) && !math.IsInf(w, 0) {
			return w + 0.0, nil
		}
	case *Object:
		if v, ok, err := instanceOf(w); ok || err != nil {
			return v, err
		}
		if len(w.Keys) == 1 && slices.Contains(tags, w.Keys[0]) {
			if xs, ok := w.Vals[0].(List); ok {
				switch w.Keys[0] {
				case "tuple":
					out := make(Tuple, len(xs))
					for k, x := range xs {
						v, err := FromWire(x)
						if err != nil {
							return nil, err
						}
						out[k] = v
					}
					return out, nil
				case "set":
					out := Set{}
					var seen []string
					for _, x := range xs {
						v, err := FromWire(x)
						if err != nil {
							return nil, err
						}
						if key := KindKey(v); !slices.Contains(seen, key) {
							seen = append(seen, key)
							out = append(out, v)
						}
					}
					return out, nil
				default:
					if allPairs(xs) {
						return mappingOf(xs)
					}
				}
			}
		}
	}
	return nil, ValueError("%s is not a value in the tagged encoding: a scalar, or one of ['tuple', 'set', 'map', 'instance'] as the only key", Repr(wire))
}

// instanceOf is the instance w encodes, ok false when it encodes none.
func instanceOf(w *Object) (any, bool, error) {
	if len(w.Keys) != 1 || w.Keys[0] != "instance" {
		return nil, false, nil
	}
	r, ok := w.Vals[0].(*Object)
	if !ok || !sameKeys(r, "fields", "at", "views") {
		return nil, false, nil
	}
	fields, _ := r.Get("fields")
	at, _ := r.Get("at")
	views, _ := r.Get("views")
	pairs, ok := fields.(List)
	if !ok || !allPairs(pairs) || !allStrings(at) || !allStrings(views) {
		return nil, false, nil
	}
	m, err := mappingOf(pairs)
	if err != nil {
		return nil, true, err
	}
	var names []string
	for _, a := range at.(List) {
		if !slices.Contains(names, a.(string)) {
			names = append(names, a.(string))
		}
	}
	sort.Strings(names)
	return Instance{m, names}, true, nil
}

func sameKeys(o *Object, keys ...string) bool {
	if len(o.Keys) != len(keys) {
		return false
	}
	for _, k := range keys {
		if !slices.Contains(o.Keys, k) {
			return false
		}
	}
	return true
}

func allPairs(xs List) bool {
	for _, x := range xs {
		if p, ok := x.(List); !ok || len(p) != 2 {
			return false
		}
	}
	return true
}

func allStrings(v any) bool {
	xs, ok := v.(List)
	if !ok {
		return false
	}
	for _, x := range xs {
		if _, ok := x.(string); !ok {
			return false
		}
	}
	return true
}

func mappingOf(pairs List) (Mapping, error) {
	var m Mapping
	var seen []string
	for _, p := range pairs {
		k, err := FromWire(p.(List)[0])
		if err != nil {
			return Mapping{}, err
		}
		v, err := FromWire(p.(List)[1])
		if err != nil {
			return Mapping{}, err
		}
		key := KindKey(k)
		if at := slices.Index(seen, key); at >= 0 {
			m.Keys[at], m.Vals[at] = k, v
			continue
		}
		seen = append(seen, key)
		m.Keys, m.Vals = append(m.Keys, k), append(m.Vals, v)
	}
	return m, nil
}

// KindKey tells values apart by kind and content (csdfbmc.values.kind_key).
func KindKey(v any) string {
	switch v := v.(type) {
	case Tuple:
		keys := make([]string, len(v))
		for k, x := range v {
			keys[k] = KindKey(x)
		}
		return "tuple(" + strings.Join(keys, ",") + ")"
	case Set:
		keys := make([]string, len(v))
		for k, x := range v {
			keys[k] = KindKey(x)
		}
		sort.Strings(keys)
		return "set(" + strings.Join(keys, ",") + ")"
	case Mapping:
		return mappingKey(v)
	case Instance:
		return mappingKey(v.fields)
	case float64:
		return "float:" + floatRepr(v+0.0)
	}
	return TypeName(v) + ":" + Repr(v)
}

func mappingKey(m Mapping) string {
	keys := make([]string, len(m.Keys))
	for k := range m.Keys {
		keys[k] = KindKey(m.Keys[k]) + "=" + KindKey(m.Vals[k])
	}
	sort.Strings(keys)
	return "map(" + strings.Join(keys, ",") + ")"
}

// ToWire is the tagged encoding of v, a value a lifted form holds.
func ToWire(v any) (any, error) {
	switch v := v.(type) {
	case nil, bool, Int, string:
		return v, nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, TypeError("%s is not a value the protocol carries: a float is finite", floatRepr(v))
		}
		return v + 0.0, nil
	case *Object:
		pairs := make(List, len(v.Keys))
		for k, key := range v.Keys {
			w, err := ToWire(v.Vals[k])
			if err != nil {
				return nil, err
			}
			pairs[k] = List{key, w}
		}
		return Obj("map", pairs), nil
	case Mapping:
		pairs := make(List, len(v.Keys))
		for k := range v.Keys {
			key, err := ToWire(v.Keys[k])
			if err != nil {
				return nil, err
			}
			w, err := ToWire(v.Vals[k])
			if err != nil {
				return nil, err
			}
			pairs[k] = List{key, w}
		}
		return Obj("map", pairs), nil
	case Tuple:
		items := make(List, len(v))
		for k, x := range v {
			w, err := ToWire(x)
			if err != nil {
				return nil, err
			}
			items[k] = w
		}
		return Obj("tuple", items), nil
	}
	return nil, TypeError("%s is not a value the protocol carries: integers, finite floats, strings, booleans, null, tuples, sets and maps", Repr(v))
}

// FormValues is form with each literal, an object of the one key value,
// mapped by value (csdfbmc.protocol.form_values).
func FormValues(form any, value func(any) (any, error)) (any, error) {
	switch f := form.(type) {
	case *Object:
		if len(f.Keys) == 1 && f.Keys[0] == "value" {
			v, err := value(f.Vals[0])
			if err != nil {
				return nil, err
			}
			return Obj("value", v), nil
		}
		out := &Object{}
		for k, key := range f.Keys {
			v, err := FormValues(f.Vals[k], value)
			if err != nil {
				return nil, err
			}
			out.Set(key, v)
		}
		return out, nil
	case List:
		out := make(List, len(f))
		for k, x := range f {
			v, err := FormValues(x, value)
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		return out, nil
	}
	return form, nil
}

// Strings is the List of ss, in order.
func Strings(ss []string) List {
	l := make(List, len(ss))
	for i, s := range ss {
		l[i] = s
	}
	return l
}
