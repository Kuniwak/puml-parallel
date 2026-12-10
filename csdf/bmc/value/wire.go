package value

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// FromWire is the value that data, a value in the evaluator protocol's
// tagged JSON encoding (csdfbmc/protocol.py), encodes. A number with a
// point or an exponent is a float and any other an integer, of any size.
func FromWire(data []byte) (*Value, error) {
	w, err := decodeJSON(data)
	if err != nil {
		return nil, fmt.Errorf("value.FromWire: %w", err)
	}
	v, err := fromJSON(w)
	if err != nil {
		return nil, fmt.Errorf("value.FromWire: %w", err)
	}
	return v, nil
}

// decodeJSON is the one JSON value of data, UTF-8, its numbers as
// json.Number.
func decodeJSON(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("the text is not UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var w any
	if err := d.Decode(&w); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("more than space follows the value")
	}
	return w, nil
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
	if clause.IsFloatText(text) {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("%s is not a finite float", text)
		}
		return Float(f)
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

// instance is the instance r, {"fields": [[key, value], ...], "at":
// [VIEW, ...], "views": [VIEW, ...]}, at the views it is at, as a clause
// sees it (docs/PROMOTION.md, Observations). A state holds an instance's
// fields alone: a reader keeping one forgets its views.
func instance(r map[string]any) (*Value, error) {
	fields, ok := r["fields"].([]any)
	if !ok || len(r) != 3 || !isViews(r["at"]) || !isViews(r["views"]) {
		return nil, fmt.Errorf("%v is not an instance: fields, at and views", r)
	}
	entries, err := entriesFromJSON(fields)
	if err != nil {
		return nil, err
	}
	var at, views []string
	for _, part := range []struct {
		dst *[]string
		w   any
	}{{&at, r["at"]}, {&views, r["views"]}} {
		for _, v := range part.w.([]any) {
			*part.dst = append(*part.dst, v.(string))
		}
	}
	return Instance(Map(entries...), at, views), nil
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
// integer without, a string escaped only where JSON must escape (not
// HTML's <, > and &, as csdfirbmc writes it), the elements of a set and the
// entries of a map in the order it was built (Members, InOrder), which a
// glue in Python keeps as csdfirbmc's FrozenSet and FrozenMap do. An instance is written
// as AppendInstanceWire writes it. A string that is not UTF-8, a rec and
// the value left out are no values the protocol carries, and are refused.
func ToWire(v *Value) ([]byte, error) {
	return AppendWire(nil, v)
}

// AppendWire is dst with v appended in the tagged JSON encoding (ToWire),
// so that a value is written into the JSON it is a part of. Refusing v, it
// gives dst back as it was given.
func AppendWire(dst []byte, v *Value) ([]byte, error) {
	b := bytes.NewBuffer(dst)
	if err := writeWire(b, v); err != nil {
		return dst, fmt.Errorf("value.AppendWire: %w", err)
	}
	return b.Bytes(), nil
}

// AppendInstanceWire is dst with an instance of a family appended as
// csdfirbmc's to_wire writes one: {"instance": {"fields": [[key, value],
// ...], "at": [VIEW, ...], "views": [VIEW, ...]}}, fields the map of the
// fields it observes, at the views it is at and views every view of its
// family, each sorted (docs/PROMOTION.md, Observations). Refusing a field,
// it gives dst back as it was given.
func AppendInstanceWire(dst []byte, fields *Value, at, views []string) ([]byte, error) {
	must(fields, "AppendInstanceWire", KindMap)
	b := bytes.NewBuffer(dst)
	b.WriteString(`{"instance":{"fields":`)
	if err := writeEntries(b, fields); err != nil {
		return dst, fmt.Errorf("value.AppendInstanceWire: %w", err)
	}
	for _, part := range []struct {
		name  string
		views []string
	}{{"at", at}, {"views", views}} {
		b.WriteString(`,"` + part.name + `":[`)
		for i, v := range slices.Sorted(slices.Values(part.views)) {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeString(b, v); err != nil {
				return dst, fmt.Errorf("value.AppendInstanceWire: %w", err)
			}
		}
		b.WriteByte(']')
	}
	b.WriteString("}}")
	return b.Bytes(), nil
}

func writeWire(b *bytes.Buffer, v *Value) error {
	switch v.kind {
	case KindNull:
		b.WriteString("null")
	case KindBool:
		b.WriteString(strconv.FormatBool(v.Truth()))
	case KindInt:
		b.WriteString(v.BigInt().String())
	case KindFloat:
		b.WriteString(clause.CanonicalFloat(v.Float64()))
	case KindString:
		return writeString(b, v.str)
	case KindTuple:
		return writeTagged(b, "tuple", v.elems, func(e *Value) error { return writeWire(b, e) })
	case KindSet:
		return writeTagged(b, "set", slices.Collect(v.Members()), func(e *Value) error { return writeWire(b, e) })
	case KindMap:
		b.WriteString(`{"map":`)
		if err := writeEntries(b, v); err != nil {
			return err
		}
		b.WriteByte('}')
	case KindInstance:
		at, views := v.Views()
		got, err := AppendInstanceWire(nil, v.rec, at, views)
		if err != nil {
			return err
		}
		b.Write(got)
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

// writeString writes s as a JSON string as csdfirbmc writes one: escaped
// where JSON must escape, every other character as it is. A string that
// is not UTF-8 is no string of JSON, and is refused.
func writeString(b *bytes.Buffer, s string) error {
	if !utf8.ValidString(s) {
		return fmt.Errorf("%q is not UTF-8", s)
	}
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
				fmt.Fprintf(b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return nil
}

// writeEntries writes the entries of the map m as a list of [key, value]
// pairs, in the order it was built (InOrder).
func writeEntries(b *bytes.Buffer, m *Value) error {
	b.WriteByte('[')
	for n, i := range m.orderOf() {
		if n > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('[')
		if err := writeWire(b, m.elems[i]); err != nil {
			return err
		}
		b.WriteByte(',')
		if err := writeWire(b, m.vals[i]); err != nil {
			return err
		}
		b.WriteByte(']')
	}
	b.WriteByte(']')
	return nil
}

// Wire is a value as the evaluator protocol carries it, in the tagged
// JSON encoding (ToWire, FromWire).
type Wire struct{ V *Value }

func (w Wire) MarshalJSON() ([]byte, error) { return ToWire(w.V) }

func (w *Wire) UnmarshalJSON(b []byte) error {
	v, err := FromWire(b)
	if err != nil {
		return err
	}
	w.V = v
	return nil
}

// Wires are vs, each as the protocol carries it.
func Wires(vs []*Value) []Wire {
	out := make([]Wire, len(vs))
	for i, v := range vs {
		out[i] = Wire{v}
	}
	return out
}

// WireLists are the Wires of each list of vss.
func WireLists(vss [][]*Value) [][]Wire {
	out := make([][]Wire, len(vss))
	for i, vs := range vss {
		out[i] = Wires(vs)
	}
	return out
}

// Unwired are the values ws carry.
func Unwired(ws []Wire) []*Value {
	out := make([]*Value, len(ws))
	for i, w := range ws {
		out[i] = w.V
	}
	return out
}

// UnwiredLists are the Unwired of each list of wss.
func UnwiredLists(wss [][]Wire) [][]*Value {
	out := make([][]*Value, len(wss))
	for i, ws := range wss {
		out[i] = Unwired(ws)
	}
	return out
}

// WireListsOfLists are the WireLists of each list of lists of vsss.
func WireListsOfLists(vsss [][][]*Value) [][][]Wire {
	out := make([][][]Wire, len(vsss))
	for i, vss := range vsss {
		out[i] = WireLists(vss)
	}
	return out
}

// UnwiredListsOfLists are the UnwiredLists of each list of lists of wsss.
func UnwiredListsOfLists(wsss [][][]Wire) [][][]*Value {
	out := make([][][]*Value, len(wsss))
	for i, wss := range wsss {
		out[i] = UnwiredLists(wss)
	}
	return out
}

// WireRecordLists are the records of each list of rss, each value as the
// protocol carries it.
func WireRecordLists(rss [][]map[string]*Value) [][]map[string]Wire {
	out := make([][]map[string]Wire, len(rss))
	for i, rs := range rss {
		out[i] = make([]map[string]Wire, len(rs))
		for j, r := range rs {
			w := make(map[string]Wire, len(r))
			for k, v := range r {
				w[k] = Wire{v}
			}
			out[i][j] = w
		}
	}
	return out
}
