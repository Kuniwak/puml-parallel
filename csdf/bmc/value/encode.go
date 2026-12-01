package value

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// FromEncoded is the value data, JSON as WriteJSON writes a value, reads
// back as when nothing says its type (csdfbmc.values.decode): an array as
// a tuple, {"at": STATE, "fields": {...}} as a rec, {"left_out": true} as
// a value left out, any other object as the map of its keys as strings,
// and a number with a point or an exponent as a float, any other as an
// integer.
func FromEncoded(data []byte) (*Value, error) {
	w, err := decodeJSON(data)
	if err != nil {
		return nil, fmt.Errorf("value.FromEncoded: %w", err)
	}
	v, err := fromEncoded(w)
	if err != nil {
		return nil, fmt.Errorf("value.FromEncoded: %w", err)
	}
	return v, nil
}

// DecodeIn is the value data, JSON as WriteJSON writes a value, encodes
// among values, the values of its type: the one whose encoding reads back
// as data does, so that an array is read as the set it encodes; data as
// FromEncoded reads it when none does (csdfbmc.values.decode). Values are
// told apart by kind (Equal).
func DecodeIn(values []*Value, data []byte) (*Value, error) {
	v, err := FromEncoded(data)
	if err != nil {
		return nil, fmt.Errorf("value.DecodeIn: %w", err)
	}
	for _, x := range values {
		var b strings.Builder
		WriteJSON(&b, x)
		if y, err := FromEncoded([]byte(b.String())); err == nil && Equal(y, v) {
			return x, nil
		}
	}
	return v, nil
}

func fromEncoded(w any) (*Value, error) {
	switch w := w.(type) {
	case nil:
		return Null, nil
	case bool:
		return Bool(w), nil
	case string:
		return String(w), nil
	case json.Number:
		return number(string(w))
	case []any:
		elems := make([]*Value, len(w))
		for i, x := range w {
			v, err := fromEncoded(x)
			if err != nil {
				return nil, err
			}
			elems[i] = v
		}
		return Tuple(elems...), nil
	case map[string]any:
		if b, ok := w["left_out"].(bool); ok && b && len(w) == 1 {
			return LeftOut, nil
		}
		if at, ok := w["at"].(string); ok && len(w) == 2 {
			if fs, ok := w["fields"]; ok {
				fields, err := fromEncoded(fs)
				if err != nil {
					return nil, err
				}
				if fields.Kind() != KindMap {
					return nil, fmt.Errorf("the fields of a rec are an object, not %v", fs)
				}
				return Rec(at, fields), nil
			}
		}
		entries := make([]Entry, 0, len(w))
		for _, k := range slices.Sorted(maps.Keys(w)) {
			v, err := fromEncoded(w[k])
			if err != nil {
				return nil, err
			}
			entries = append(entries, Entry{String(k), v})
		}
		return Map(entries...), nil
	}
	return nil, fmt.Errorf("%v is no JSON value", w)
}

// WriteJSON writes v to b as csdfbmc.values.encode carries it in JSON: a map
// as an object keyed by Python's str of each key, in the order it was
// built; a tuple and a set as an array; a rec as {"at", "fields"}; a
// value left out as {"left_out": true}.
func WriteJSON(b *strings.Builder, v *Value) {
	switch v.Kind() {
	case KindNull:
		b.WriteString("null")
	case KindLeftOut:
		b.WriteString(`{"left_out": true}`)
	case KindBool:
		b.WriteString(strconv.FormatBool(v.Truth()))
	case KindInt:
		b.WriteString(v.String())
	case KindFloat:
		b.WriteString(PythonFloat(v.Float64()))
	case KindString:
		b.WriteString(QuoteJSON(v.Str()))
	case KindTuple, KindSet:
		b.WriteString("[")
		i := 0
		for e := range v.Elems() {
			if i > 0 {
				b.WriteString(", ")
			}
			WriteJSON(b, e)
			i++
		}
		b.WriteString("]")
	case KindRec:
		b.WriteString(`{"at": ` + QuoteJSON(v.State()) + `, "fields": `)
		WriteJSON(b, v.Fields())
		b.WriteString("}")
	case KindMap:
		b.WriteString("{")
		i := 0
		for k, x := range v.InOrder() {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(QuoteJSON(PythonStr(k)) + ": ")
			WriteJSON(b, x)
			i++
		}
		b.WriteString("}")
	default:
		b.WriteString(QuoteJSON(v.String()))
	}
}

// QuoteJSON is s as Python's json.dumps writes it with ensure_ascii
// false.
func QuoteJSON(s string) string {
	var b strings.Builder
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
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
