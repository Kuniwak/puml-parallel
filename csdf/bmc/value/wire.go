package value

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// FromWire is the value that data, a value in the evaluator protocol's
// tagged JSON encoding (csdfbmc/protocol.py), encodes. A number with a
// point or an exponent is a float and any other an integer, of any size.
func FromWire(data []byte) (*Value, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var w any
	if err := d.Decode(&w); err != nil {
		return nil, fmt.Errorf("value.FromWire: %w", err)
	}
	v, err := fromJSON(w)
	if err != nil {
		return nil, fmt.Errorf("value.FromWire: %w", err)
	}
	return v, nil
}

func fromJSON(w any) (*Value, error) {
	switch w := w.(type) {
	case nil:
		return Null, nil
	case bool:
		return Bool(w), nil
	case string:
		return String(w), nil
	case json.Number:
		return number(string(w))
	case map[string]any:
		if r, ok := w["instance"].(map[string]any); ok && len(w) == 1 {
			return instance(r)
		}
		if len(w) == 1 {
			for tag, items := range w {
				if items, ok := items.([]any); ok {
					return tagged(tag, items)
				}
			}
		}
	}
	return nil, fmt.Errorf("%v is not a value in the tagged encoding", w)
}

// number is the integer or the float the JSON number text spells.
func number(text string) (*Value, error) {
	if strings.ContainsAny(text, ".eE") {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("%s is not a finite float", text)
		}
		return Float(f), nil
	}
	i, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, fmt.Errorf("%s is not an integer", text)
	}
	return BigInt(i), nil
}

// tagged is the container of the tag whose items are items.
func tagged(tag string, items []any) (*Value, error) {
	switch tag {
	case "tuple", "set":
		elems, err := allFromJSON(items)
		if err != nil {
			return nil, err
		}
		if tag == "tuple" {
			return Tuple(elems...), nil
		}
		return Set(elems...), nil
	case "map":
		entries, err := entriesFromJSON(items)
		if err != nil {
			return nil, err
		}
		return Map(entries...), nil
	}
	return nil, fmt.Errorf("%q is no tag of the tagged encoding", tag)
}

func allFromJSON(ws []any) ([]*Value, error) {
	vs := make([]*Value, len(ws))
	for i, w := range ws {
		v, err := fromJSON(w)
		if err != nil {
			return nil, err
		}
		vs[i] = v
	}
	return vs, nil
}

// entriesFromJSON are the entries of a map whose items are [key, value]
// pairs.
func entriesFromJSON(items []any) ([]Entry, error) {
	entries := make([]Entry, len(items))
	for i, item := range items {
		kv, ok := item.([]any)
		if !ok || len(kv) != 2 {
			return nil, fmt.Errorf("%v is not an entry of a map, a [key, value] pair", item)
		}
		pair, err := allFromJSON(kv)
		if err != nil {
			return nil, err
		}
		entries[i] = Entry{pair[0], pair[1]}
	}
	return entries, nil
}

// instance is the map of the fields of the instance r, {"fields": [[key,
// value], ...], "at": [VIEW, ...], "views": [VIEW, ...]}. A state holds an
// instance's fields alone, so its views are read and dropped.
func instance(r map[string]any) (*Value, error) {
	fields, ok := r["fields"].([]any)
	if !ok || len(r) != 3 || !isViews(r["at"]) || !isViews(r["views"]) {
		return nil, fmt.Errorf("%v is not an instance: fields, at and views", r)
	}
	entries, err := entriesFromJSON(fields)
	if err != nil {
		return nil, err
	}
	return Map(entries...), nil
}

// isViews says whether w is a list of views, each a string.
func isViews(w any) bool {
	vs, ok := w.([]any)
	if !ok {
		return false
	}
	for _, v := range vs {
		if _, ok := v.(string); !ok {
			return false
		}
	}
	return true
}

// ToWire is v in the evaluator protocol's tagged JSON encoding, the
// inverse of FromWire: a float spelled with a point or an exponent, an
// integer without, and the elements of a set and the entries of a map in
// their order (Compare). A rec and the value left out cross the protocol
// as no value of their own, and are refused.
func ToWire(v *Value) ([]byte, error) {
	var b bytes.Buffer
	if err := writeWire(&b, v); err != nil {
		return nil, fmt.Errorf("value.ToWire: %w", err)
	}
	return b.Bytes(), nil
}

func writeWire(b *bytes.Buffer, v *Value) error {
	switch v.kind {
	case KindNull:
		b.WriteString("null")
	case KindBool:
		b.WriteString(strconv.FormatBool(v.num == 1))
	case KindInt:
		b.WriteString(v.BigInt().String())
	case KindFloat:
		b.WriteString(floatText(math.Float64frombits(v.num)))
	case KindString:
		s, _ := json.Marshal(v.str)
		b.Write(s)
	case KindTuple:
		return writeTagged(b, "tuple", v.elems, func(e *Value) error { return writeWire(b, e) })
	case KindSet:
		return writeTagged(b, "set", v.elems, func(e *Value) error { return writeWire(b, e) })
	case KindMap:
		return writeTagged(b, "map", v.elems, func(k *Value) error {
			b.WriteByte('[')
			if err := writeWire(b, k); err != nil {
				return err
			}
			val, _ := v.Get(k)
			b.WriteByte(',')
			if err := writeWire(b, val); err != nil {
				return err
			}
			b.WriteByte(']')
			return nil
		})
	default:
		return fmt.Errorf("%v is not a value the protocol carries", v)
	}
	return nil
}

// writeTagged writes {"tag":[...]}, its items written by write, one for
// each of elems.
func writeTagged(b *bytes.Buffer, tag string, elems []*Value, write func(*Value) error) error {
	b.WriteString(`{"` + tag + `":[`)
	for i, e := range elems {
		if i > 0 {
			b.WriteByte(',')
		}
		if err := write(e); err != nil {
			return err
		}
	}
	b.WriteString("]}")
	return nil
}

// floatText is f spelled as JSON spells a float: with a point or an
// exponent, so that it is not read as an integer.
func floatText(f float64) string {
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}
