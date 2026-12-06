// Package pyjson holds JSON as the glues written in Python hold it
// (csdfbmc/protocol.py): an object keeps the order of its keys, an
// integer has no bound, a value of the tagged encoding is a tuple, a set,
// a map or an instance (FromWire, ToWire), and a value is shown as Python
// shows it (Repr) and written as json.dumps writes it (Dumps), so that a
// glue written in Go answers byte for byte as its Python twin did.
//
// A Value is one of: nil, bool, *big.Int, float64, string, List, *Object,
// Tuple, *Map, *Set or *Instance.
package pyjson

import (
	"math/big"
	"slices"
	"sort"
	"strings"
)

// Value is a value of this package (see the package's doc).
type Value = any

// List is a JSON array.
type List []Value

// Tuple is a tuple of the tagged encoding.
type Tuple []Value

// Object is a JSON object, its keys in the order they came; a key given
// again keeps its place and takes the later value, as a Python dict does.
type Object struct {
	keys   []string
	values map[string]Value
}

// NewObject is the object of the keys and values kv, alternating.
func NewObject(kv ...any) *Object {
	o := &Object{values: map[string]Value{}}
	for i := 0; i+1 < len(kv); i += 2 {
		o.Set(kv[i].(string), kv[i+1])
	}
	return o
}

// Set puts v at k.
func (o *Object) Set(k string, v Value) {
	if o.values == nil {
		o.values = map[string]Value{}
	}
	if _, ok := o.values[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.values[k] = v
}

// Get is the value at k.
func (o *Object) Get(k string) (Value, bool) {
	v, ok := o.values[k]
	return v, ok
}

// Keys are the keys in order.
func (o *Object) Keys() []string { return slices.Clone(o.keys) }

// Len is the number of keys.
func (o *Object) Len() int { return len(o.keys) }

// Entry is an entry of a Map.
type Entry struct {
	Key, Value Value
}

// Map is a map of the tagged encoding (csdfbmc.values.FrozenMap): its
// keys told apart by kind, a key given again keeping its place and taking
// the later entry.
type Map struct {
	Entries []Entry
}

// NewMap is the map of entries.
func NewMap(entries []Entry) *Map {
	m := &Map{}
	at := map[string]int{}
	for _, e := range entries {
		k := KindKey(e.Key)
		if i, ok := at[k]; ok {
			m.Entries[i] = e
			continue
		}
		at[k] = len(m.Entries)
		m.Entries = append(m.Entries, e)
	}
	return m
}

// Set is a set of the tagged encoding (csdfbmc.values.FrozenSet), its
// elements told apart by kind.
type Set struct {
	Items []Value
}

// NewSet is the set of items.
func NewSet(items []Value) *Set {
	s := &Set{}
	at := map[string]int{}
	for _, x := range items {
		k := KindKey(x)
		if i, ok := at[k]; ok {
			s.Items[i] = x
			continue
		}
		at[k] = len(s.Items)
		s.Items = append(s.Items, x)
	}
	return s
}

// Instance is an instance of the tagged encoding (csdfbmc.values.Instance):
// the map of its fields, the views it is at and the views of its family.
type Instance struct {
	Map
	At, Views []string
}

// KindKey is v as a key telling values apart by kind as well as by
// content (csdfbmc.values.kind_key).
func KindKey(v Value) string {
	switch x := v.(type) {
	case nil:
		return "n"
	case bool:
		if x {
			return "bT"
		}
		return "bF"
	case *big.Int:
		return "i" + x.String()
	case float64:
		return "f" + FloatRepr(x+0)
	case string:
		return "s" + strings.ReplaceAll(strings.ReplaceAll(x, `\`, `\\`), ",", `\,`)
	case Tuple:
		keys := make([]string, len(x))
		for i, e := range x {
			keys[i] = KindKey(e)
		}
		return "t(" + strings.Join(keys, ",") + ")"
	case *Map:
		return "m" + entriesKey(x.Entries)
	case *Instance:
		return "m" + entriesKey(x.Entries)
	case *Set:
		keys := make([]string, len(x.Items))
		for i, e := range x.Items {
			keys[i] = KindKey(e)
		}
		sort.Strings(keys)
		return "S{" + strings.Join(keys, ",") + "}"
	case *Object:
		entries := make([]Entry, 0, x.Len())
		for _, k := range x.keys {
			entries = append(entries, Entry{k, x.values[k]})
		}
		return "m" + entriesKey(entries)
	case List:
		keys := make([]string, len(x))
		for i, e := range x {
			keys[i] = KindKey(e)
		}
		return "l[" + strings.Join(keys, ",") + "]"
	}
	return "?"
}

func entriesKey(entries []Entry) string {
	keys := make([]string, len(entries))
	for i, e := range entries {
		keys[i] = "(" + KindKey(e.Key) + ":" + KindKey(e.Value) + ")"
	}
	sort.Strings(keys)
	return "{" + strings.Join(keys, ",") + "}"
}

// Int is n as a Value.
func Int(n int64) *big.Int { return big.NewInt(n) }
