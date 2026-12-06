package pyjson

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

// Error is an exception as Python raises it: Type its class's name and
// Msg its message.
type Error struct {
	Type, Msg string
}

// Error is the exception as a glue answers it, "TYPE: MESSAGE".
func (e *Error) Error() string { return e.Type + ": " + e.Msg }

// Errorf is the exception of the class typ with the formatted message.
func Errorf(typ, format string, args ...any) *Error {
	return &Error{Type: typ, Msg: fmt.Sprintf(format, args...)}
}

// FromWire is the value wire encodes in the tagged encoding
// (csdfbmc.protocol.from_wire).
func FromWire(wire Value) (Value, error) {
	switch x := wire.(type) {
	case nil, bool, *big.Int, string:
		return wire, nil
	case float64:
		if !math.IsInf(x, 0) && !math.IsNaN(x) {
			return x + 0, nil
		}
	case *Object:
		if inst, ok, err := instanceFromWire(x); ok || err != nil {
			return inst, err
		}
		if x.Len() == 1 {
			tag := x.keys[0]
			items, isList := x.values[tag].(List)
			switch {
			case isList && tag == "tuple":
				out := make(Tuple, len(items))
				for i, w := range items {
					v, err := FromWire(w)
					if err != nil {
						return nil, err
					}
					out[i] = v
				}
				return out, nil
			case isList && tag == "set":
				out := make([]Value, len(items))
				for i, w := range items {
					v, err := FromWire(w)
					if err != nil {
						return nil, err
					}
					out[i] = v
				}
				return NewSet(out), nil
			case isList && tag == "map" && allPairs(items):
				entries, err := entriesFromWire(items)
				if err != nil {
					return nil, err
				}
				return NewMap(entries), nil
			}
		}
	}
	return nil, Errorf("ValueError", "%s is not a value in the tagged encoding: a scalar, or one of ['tuple', 'set', 'map', 'instance'] as the only key", Repr(wire))
}

func allPairs(items List) bool {
	for _, kv := range items {
		if l, ok := kv.(List); !ok || len(l) != 2 {
			return false
		}
	}
	return true
}

func entriesFromWire(items List) ([]Entry, error) {
	entries := make([]Entry, len(items))
	for i, kv := range items {
		l := kv.(List)
		k, err := FromWire(l[0])
		if err != nil {
			return nil, err
		}
		v, err := FromWire(l[1])
		if err != nil {
			return nil, err
		}
		entries[i] = Entry{k, v}
	}
	return entries, nil
}

func instanceFromWire(o *Object) (Value, bool, error) {
	if o.Len() != 1 || o.keys[0] != "instance" {
		return nil, false, nil
	}
	r, ok := o.values["instance"].(*Object)
	if !ok || r.Len() != 3 {
		return nil, false, nil
	}
	fields, ok1 := r.values["fields"].(List)
	at, ok2 := strings_(r.values["at"])
	views, ok3 := strings_(r.values["views"])
	if !ok1 || !ok2 || !ok3 || !allPairs(fields) {
		return nil, false, nil
	}
	entries, err := entriesFromWire(fields)
	if err != nil {
		return nil, true, err
	}
	return &Instance{Map: *NewMap(entries), At: at, Views: views}, true, nil
}

func strings_(v Value) ([]string, bool) {
	l, ok := v.(List)
	if !ok {
		return nil, false
	}
	out := make([]string, len(l))
	for i, x := range l {
		s, ok := x.(string)
		if !ok {
			return nil, false
		}
		out[i] = s
	}
	return out, true
}

// ToWire is value in the tagged encoding (csdfbmc.protocol.to_wire).
func ToWire(value Value) (Value, error) {
	switch x := value.(type) {
	case nil, bool, *big.Int, string:
		return value, nil
	case float64:
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return nil, Errorf("TypeError", "%s is not a value the protocol carries: a float is finite", Repr(x))
		}
		return x + 0, nil
	case *Instance:
		fields, err := entriesToWire(x.Entries)
		if err != nil {
			return nil, err
		}
		at, views := List{}, List{}
		for _, a := range sortedUnique(x.At) {
			at = append(at, a)
		}
		for _, a := range sortedUnique(x.Views) {
			views = append(views, a)
		}
		return NewObject("instance", NewObject("fields", fields, "at", at, "views", views)), nil
	case *Map:
		entries, err := entriesToWire(x.Entries)
		if err != nil {
			return nil, err
		}
		return NewObject("map", entries), nil
	case Tuple:
		out := List{}
		for _, v := range x {
			w, err := ToWire(v)
			if err != nil {
				return nil, err
			}
			out = append(out, w)
		}
		return NewObject("tuple", out), nil
	case *Set:
		out := List{}
		for _, v := range x.Items {
			w, err := ToWire(v)
			if err != nil {
				return nil, err
			}
			out = append(out, w)
		}
		sort.SliceStable(out, func(i, j int) bool { return dumpsSorted(out[i]) < dumpsSorted(out[j]) })
		return NewObject("set", out), nil
	}
	return nil, Errorf("TypeError", "%s is not a value the protocol carries: integers, finite floats, strings, booleans, null, tuples, sets and maps", Repr(value))
}

func entriesToWire(entries []Entry) (List, error) {
	out := List{}
	for _, e := range entries {
		k, err := ToWire(e.Key)
		if err != nil {
			return nil, err
		}
		v, err := ToWire(e.Value)
		if err != nil {
			return nil, err
		}
		out = append(out, List{k, v})
	}
	return out, nil
}

// dumpsSorted is v as json.dumps(v, sort_keys=True, ensure_ascii=False).
func dumpsSorted(v Value) string {
	if o, ok := v.(*Object); ok {
		keys := o.Keys()
		sort.Strings(keys)
		var b strings.Builder
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteString(", ")
			}
			dumpString(&b, k)
			b.WriteString(": ")
			b.WriteString(dumpsSorted(o.values[k]))
		}
		b.WriteByte('}')
		return b.String()
	}
	if l, ok := v.(List); ok {
		parts := make([]string, len(l))
		for i, x := range l {
			parts[i] = dumpsSorted(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return Dumps(v)
}

// FormValues is form, a FORM of render or lift, with the value of each
// literal TERM, an object of the one key "value", mapped by f
// (csdfbmc.protocol.form_values).
func FormValues(form Value, f func(Value) (Value, error)) (Value, error) {
	switch x := form.(type) {
	case *Object:
		if x.Len() == 1 && x.keys[0] == "value" {
			v, err := f(x.values["value"])
			if err != nil {
				return nil, err
			}
			return NewObject("value", v), nil
		}
		out := NewObject()
		for _, k := range x.keys {
			v, err := FormValues(x.values[k], f)
			if err != nil {
				return nil, err
			}
			out.Set(k, v)
		}
		return out, nil
	case List:
		out := make(List, len(x))
		for i, v := range x {
			w, err := FormValues(v, f)
			if err != nil {
				return nil, err
			}
			out[i] = w
		}
		return out, nil
	}
	return form, nil
}
