package nlglue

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

// The values the glue reads and writes, as Python's json module reads and
// writes them, so that the glue answers what csdfbmc.nl_glue answers byte
// for byte: nil (None), bool, pyInt, float64, string, list, *object, and the
// values of the tagged encoding a request's literals are read as (tuple,
// set, mapping, instance).
type (
	// pyInt is an integer of any size.
	pyInt struct{ n *big.Int }
	// list is a JSON array.
	list []any
	// object is a JSON object, its keys in the order first written.
	object struct {
		keys []string
		vals []any
	}
	tuple   []any
	set     []any
	mapping struct{ keys, vals []any }
	// instance is an instance of a family: the map of its fields and the
	// views it is at.
	instance struct {
		fields mapping
		at     []string
	}
)

func intOf(i int) pyInt { return pyInt{big.NewInt(int64(i))} }

// small is i as an int, ok false when it does not fit.
func (i pyInt) small() (int, bool) {
	if !i.n.IsInt64() || i.n.Int64() > math.MaxInt32 || i.n.Int64() < math.MinInt32 {
		return 0, false
	}
	return int(i.n.Int64()), true
}

func obj(kv ...any) *object {
	o := &object{}
	for k := 0; k < len(kv); k += 2 {
		o.set(kv[k].(string), kv[k+1])
	}
	return o
}

// set puts value at key: a key written again keeps its place and takes
// the value written last.
func (o *object) set(key string, value any) {
	if k := slices.Index(o.keys, key); k >= 0 {
		o.vals[k] = value
		return
	}
	o.keys = append(o.keys, key)
	o.vals = append(o.vals, value)
}

func (o *object) get(key string) (any, bool) {
	if k := slices.Index(o.keys, key); k >= 0 {
		return o.vals[k], true
	}
	return nil, false
}

// pyError is an exception of Python: its class and its message.
type pyError struct{ class, msg string }

func (e *pyError) Error() string { return e.msg }

func valueError(format string, args ...any) error {
	return &pyError{"ValueError", fmt.Sprintf(format, args...)}
}

func typeError(format string, args ...any) error {
	return &pyError{"TypeError", fmt.Sprintf(format, args...)}
}

// typeName is the name of the Python type of v.
func typeName(v any) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case pyInt:
		return "int"
	case float64:
		return "float"
	case string:
		return "str"
	case list:
		return "list"
	case *object:
		return "dict"
	case tuple:
		return "tuple"
	case set:
		return "FrozenSet"
	case mapping:
		return "FrozenMap"
	case instance:
		return "Instance"
	}
	return fmt.Sprintf("%T", v)
}

// item is v[key], as Python reads it of a string key.
func item(v any, key string) (any, error) {
	switch v := v.(type) {
	case *object:
		if x, ok := v.get(key); ok {
			return x, nil
		}
		return nil, &pyError{"KeyError", repr(key)}
	case list:
		return nil, typeError("list indices must be integers or slices, not str")
	case string:
		return nil, typeError("string indices must be integers, not 'str'")
	}
	return nil, typeError("'%s' object is not subscriptable", typeName(v))
}

// length is len(v).
func length(v any) (int, error) {
	switch v := v.(type) {
	case list:
		return len(v), nil
	case *object:
		return len(v.keys), nil
	case string:
		return utf8.RuneCountInString(v), nil
	}
	return 0, typeError("object of type '%s' has no len()", typeName(v))
}

// items is what iterating v gives: a list's items, a string's
// characters, an object's keys.
func items(v any) ([]any, error) {
	switch v := v.(type) {
	case list:
		return v, nil
	case *object:
		out := make([]any, len(v.keys))
		for k, key := range v.keys {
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
	return nil, typeError("'%s' object is not iterable", typeName(v))
}

// hashable says whether v may key a dict, the error Python gives if not.
func hashable(v any) error {
	switch v.(type) {
	case list, *object:
		return typeError("cannot use '%s' as a dict key (unhashable type: '%s')", typeName(v), typeName(v))
	}
	return nil
}

// equal is Python's ==: a truth value, an integer and a float are equal
// when their numbers are.
func equal(a, b any) bool {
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
	case list:
		b, ok := b.(list)
		return ok && slices.EqualFunc(a, b, equal)
	case *object:
		b, ok := b.(*object)
		if !ok || len(a.keys) != len(b.keys) {
			return false
		}
		for k, key := range a.keys {
			y, ok := b.get(key)
			if !ok || !equal(a.vals[k], y) {
				return false
			}
		}
		return true
	}
	return false
}

// number is a bool, a pyInt or a finite float64 as an exact number.
func number(v any) (*big.Float, bool) {
	switch v := v.(type) {
	case bool:
		if v {
			return big.NewFloat(1), true
		}
		return big.NewFloat(0), true
	case pyInt:
		return new(big.Float).SetInt(v.n), true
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

// strRepr is repr of a string.
func strRepr(s string) string {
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

// repr is Python's repr of v.
func repr(v any) string {
	switch v := v.(type) {
	case nil:
		return "None"
	case bool:
		if v {
			return "True"
		}
		return "False"
	case pyInt:
		return v.n.String()
	case float64:
		return floatRepr(v)
	case string:
		return strRepr(v)
	case list:
		return "[" + joinRepr(v) + "]"
	case *object:
		parts := make([]string, len(v.keys))
		for k, key := range v.keys {
			parts[k] = strRepr(key) + ": " + repr(v.vals[k])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case tuple:
		if len(v) == 1 {
			return "(" + repr(v[0]) + ",)"
		}
		return "(" + joinRepr(v) + ")"
	case set:
		if len(v) == 0 {
			return "set()"
		}
		return "{" + joinRepr(v) + "}"
	case mapping:
		parts := make([]string, len(v.keys))
		for k := range v.keys {
			parts[k] = repr(v.keys[k]) + ": " + repr(v.vals[k])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case instance:
		at := make(list, len(v.at))
		for k, a := range v.at {
			at[k] = a
		}
		return "Instance(" + repr(v.fields) + ", at=" + repr(at) + ")"
	}
	return fmt.Sprint(v)
}

func joinRepr(vs []any) string {
	parts := make([]string, len(vs))
	for k, v := range vs {
		parts[k] = repr(v)
	}
	return strings.Join(parts, ", ")
}

// str is Python's str of v: a string itself, anything else its repr.
func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return repr(v)
}

// dumps is json.dumps(v, ensure_ascii=False).
func dumps(v any) string {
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
	case pyInt:
		b.WriteString(v.n.String())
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
	case list:
		b.WriteByte('[')
		for k, x := range v {
			if k > 0 {
				b.WriteString(", ")
			}
			writeJSON(b, x)
		}
		b.WriteByte(']')
	case *object:
		b.WriteByte('{')
		for k, key := range v.keys {
			if k > 0 {
				b.WriteString(", ")
			}
			writeJSONString(b, key)
			b.WriteString(": ")
			writeJSON(b, v.vals[k])
		}
		b.WriteByte('}')
	default:
		panic(fmt.Sprintf("nlglue: %T is no JSON", v))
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

// fromWire is the value wire encodes.
func fromWire(wire any) (any, error) {
	switch w := wire.(type) {
	case nil, bool, pyInt, string:
		return w, nil
	case float64:
		if !math.IsNaN(w) && !math.IsInf(w, 0) {
			return w + 0.0, nil
		}
	case *object:
		if v, ok, err := instanceOf(w); ok || err != nil {
			return v, err
		}
		if len(w.keys) == 1 && slices.Contains(tags, w.keys[0]) {
			if xs, ok := w.vals[0].(list); ok {
				switch w.keys[0] {
				case "tuple":
					out := make(tuple, len(xs))
					for k, x := range xs {
						v, err := fromWire(x)
						if err != nil {
							return nil, err
						}
						out[k] = v
					}
					return out, nil
				case "set":
					out := set{}
					var seen []string
					for _, x := range xs {
						v, err := fromWire(x)
						if err != nil {
							return nil, err
						}
						if key := kindKey(v); !slices.Contains(seen, key) {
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
	return nil, valueError("%s is not a value in the tagged encoding: a scalar, or one of ['tuple', 'set', 'map', 'instance'] as the only key", repr(wire))
}

// instanceOf is the instance w encodes, ok false when it encodes none.
func instanceOf(w *object) (any, bool, error) {
	if len(w.keys) != 1 || w.keys[0] != "instance" {
		return nil, false, nil
	}
	r, ok := w.vals[0].(*object)
	if !ok || !sameKeys(r, "fields", "at", "views") {
		return nil, false, nil
	}
	fields, _ := r.get("fields")
	at, _ := r.get("at")
	views, _ := r.get("views")
	pairs, ok := fields.(list)
	if !ok || !allPairs(pairs) || !allStrings(at) || !allStrings(views) {
		return nil, false, nil
	}
	m, err := mappingOf(pairs)
	if err != nil {
		return nil, true, err
	}
	var names []string
	for _, a := range at.(list) {
		if !slices.Contains(names, a.(string)) {
			names = append(names, a.(string))
		}
	}
	sort.Strings(names)
	return instance{m, names}, true, nil
}

func sameKeys(o *object, keys ...string) bool {
	if len(o.keys) != len(keys) {
		return false
	}
	for _, k := range keys {
		if !slices.Contains(o.keys, k) {
			return false
		}
	}
	return true
}

func allPairs(xs list) bool {
	for _, x := range xs {
		if p, ok := x.(list); !ok || len(p) != 2 {
			return false
		}
	}
	return true
}

func allStrings(v any) bool {
	xs, ok := v.(list)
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

func mappingOf(pairs list) (mapping, error) {
	var m mapping
	var seen []string
	for _, p := range pairs {
		k, err := fromWire(p.(list)[0])
		if err != nil {
			return mapping{}, err
		}
		v, err := fromWire(p.(list)[1])
		if err != nil {
			return mapping{}, err
		}
		key := kindKey(k)
		if at := slices.Index(seen, key); at >= 0 {
			m.keys[at], m.vals[at] = k, v
			continue
		}
		seen = append(seen, key)
		m.keys, m.vals = append(m.keys, k), append(m.vals, v)
	}
	return m, nil
}

// kindKey tells values apart by kind and content (csdfbmc.values.kind_key).
func kindKey(v any) string {
	switch v := v.(type) {
	case tuple:
		keys := make([]string, len(v))
		for k, x := range v {
			keys[k] = kindKey(x)
		}
		return "tuple(" + strings.Join(keys, ",") + ")"
	case set:
		keys := make([]string, len(v))
		for k, x := range v {
			keys[k] = kindKey(x)
		}
		sort.Strings(keys)
		return "set(" + strings.Join(keys, ",") + ")"
	case mapping:
		return mappingKey(v)
	case instance:
		return mappingKey(v.fields)
	case float64:
		return "float:" + floatRepr(v+0.0)
	}
	return typeName(v) + ":" + repr(v)
}

func mappingKey(m mapping) string {
	keys := make([]string, len(m.keys))
	for k := range m.keys {
		keys[k] = kindKey(m.keys[k]) + "=" + kindKey(m.vals[k])
	}
	sort.Strings(keys)
	return "map(" + strings.Join(keys, ",") + ")"
}

// toWire is the tagged encoding of v, a value a lifted form holds.
func toWire(v any) (any, error) {
	switch v := v.(type) {
	case nil, bool, pyInt, string:
		return v, nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, typeError("%s is not a value the protocol carries: a float is finite", floatRepr(v))
		}
		return v + 0.0, nil
	case *object:
		pairs := make(list, len(v.keys))
		for k, key := range v.keys {
			w, err := toWire(v.vals[k])
			if err != nil {
				return nil, err
			}
			pairs[k] = list{key, w}
		}
		return obj("map", pairs), nil
	}
	return nil, typeError("%s is not a value the protocol carries: integers, finite floats, strings, booleans, null, tuples, sets and maps", repr(v))
}

// formValues is form with each literal, an object of the one key value,
// mapped by value (csdfbmc.protocol.form_values).
func formValues(form any, value func(any) (any, error)) (any, error) {
	switch f := form.(type) {
	case *object:
		if len(f.keys) == 1 && f.keys[0] == "value" {
			v, err := value(f.vals[0])
			if err != nil {
				return nil, err
			}
			return obj("value", v), nil
		}
		out := &object{}
		for k, key := range f.keys {
			v, err := formValues(f.vals[k], value)
			if err != nil {
				return nil, err
			}
			out.set(key, v)
		}
		return out, nil
	case list:
		out := make(list, len(f))
		for k, x := range f {
			v, err := formValues(x, value)
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		return out, nil
	}
	return form, nil
}
