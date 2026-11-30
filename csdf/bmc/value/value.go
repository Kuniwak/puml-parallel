package value

import (
	"cmp"
	"iter"
	"math"
	"math/big"
	"slices"
	"strings"
)

// Kind is the kind of a value: values of two kinds are never equal.
type Kind uint8

const (
	KindNull Kind = iota
	KindBool
	KindInt
	KindFloat
	KindString
	KindLeftOut
	KindTuple
	KindSet
	KindMap
	KindRec
)

// Value is an immutable value of the checker's model.
type Value struct {
	kind  Kind
	num   uint64
	str   string
	elems []*Value // a tuple's or a set's elements, a map's keys
	vals  []*Value // a map's values, vals[i] that of elems[i]
	rec   *Value   // a rec's fields
}

// Null is the value null.
var Null = &Value{kind: KindNull}

// LeftOut is the value the walk keeps for a variable the cone of influence
// leaves out: one value, whatever the variable held.
var LeftOut = &Value{kind: KindLeftOut}

// Bool is the truth value b.
func Bool(b bool) *Value {
	if b {
		return &Value{kind: KindBool, num: 1}
	}
	return &Value{kind: KindBool}
}

// Int is the integer i.
func Int(i int64) *Value { return &Value{kind: KindInt, num: uint64(i)} }

// BigInt is the integer i, of any size. One that fits an int64 is Int of
// it; a larger one is held as its decimal text, so that equal integers
// have equal parts.
func BigInt(i *big.Int) *Value {
	if i.IsInt64() {
		return Int(i.Int64())
	}
	return &Value{kind: KindInt, str: i.String()}
}

// Float is the float f, its zero unsigned: negative zero is zero
// (docs/CLAUSE_DESIGN.md, Literals).
func Float(f float64) *Value { return &Value{kind: KindFloat, num: math.Float64bits(f + 0.0)} }

// String is the string s.
func String(s string) *Value { return &Value{kind: KindString, str: s} }

// Tuple is the tuple of elems, in order.
func Tuple(elems ...*Value) *Value { return &Value{kind: KindTuple, elems: elems} }

// Set is the set of elems, each kept once.
func Set(elems ...*Value) *Value {
	es := slices.Clone(elems)
	slices.SortFunc(es, Compare)
	return &Value{kind: KindSet, elems: slices.CompactFunc(es, Equal)}
}

// Entry is an entry of a map: a key and its value.
type Entry struct {
	Key, Val *Value
}

// Map is the map of entries, a key's value the last given for it. Its keys
// are told apart by kind, as values are (Equal).
func Map(entries ...Entry) *Value {
	es := slices.Clone(entries)
	slices.SortStableFunc(es, func(a, b Entry) int { return Compare(a.Key, b.Key) })
	m := &Value{kind: KindMap, elems: make([]*Value, 0, len(es)), vals: make([]*Value, 0, len(es))}
	for i, e := range es {
		if i+1 < len(es) && Equal(e.Key, es[i+1].Key) {
			continue
		}
		m.elems = append(m.elems, e.Key)
		m.vals = append(m.vals, e.Val)
	}
	return m
}

// Get is the value of key in the map m, and whether m has key.
func (m *Value) Get(key *Value) (*Value, bool) {
	i, ok := m.find(key)
	if !ok {
		return nil, false
	}
	return m.vals[i], true
}

// Set is the map m with key's value val; m is left as it is.
func (m *Value) Set(key, val *Value) *Value {
	i, ok := m.find(key)
	n := &Value{kind: KindMap}
	if ok {
		n.elems = m.elems
		n.vals = slices.Clone(m.vals)
		n.vals[i] = val
		return n
	}
	n.elems = slices.Insert(slices.Clone(m.elems), i, key)
	n.vals = slices.Insert(slices.Clone(m.vals), i, val)
	return n
}

// Without is the map m without key; m is left as it is.
func (m *Value) Without(key *Value) *Value {
	i, ok := m.find(key)
	if !ok {
		return m
	}
	return &Value{kind: KindMap,
		elems: slices.Delete(slices.Clone(m.elems), i, i+1),
		vals:  slices.Delete(slices.Clone(m.vals), i, i+1)}
}

// Entries are the entries of the map m, in the order of their keys
// (Compare).
func (m *Value) Entries() iter.Seq2[*Value, *Value] {
	return func(yield func(*Value, *Value) bool) {
		for i, k := range m.elems {
			if !yield(k, m.vals[i]) {
				return
			}
		}
	}
}

// find is the index of key among the keys of m, or where it would go, and
// whether m has it.
func (m *Value) find(key *Value) (int, bool) {
	return slices.BinarySearchFunc(m.elems, key, Compare)
}

// Rec is an instance of a family: the state of its local diagram and the
// map of its fields. The state is a position, not a value
// (docs/CLAUSE_DESIGN.md, control state).
func Rec(state string, fields *Value) *Value {
	return &Value{kind: KindRec, str: state, rec: fields}
}

// State is the state of the rec r.
func (r *Value) State() string { return r.str }

// Fields is the map of the fields of the rec r.
func (r *Value) Fields() *Value { return r.rec }

// Str is the text of the string v.
func (v *Value) Str() string { return v.str }

// Len is the number of elements of a tuple or a set, or of entries of a
// map.
func (v *Value) Len() int { return len(v.elems) }

// Equal says whether a and b are one value: of one kind, with equal parts.
func Equal(a, b *Value) bool {
	return a.kind == b.kind && a.num == b.num && a.str == b.str &&
		slices.EqualFunc(a.elems, b.elems, Equal) && slices.EqualFunc(a.vals, b.vals, Equal) &&
		(a.rec == nil) == (b.rec == nil) && (a.rec == nil || Equal(a.rec, b.rec))
}

// Compare orders values totally, in an order that is the same in every
// run: by kind, then by content. It is 0 exactly when the values are
// Equal.
func Compare(a, b *Value) int {
	if c := cmp.Compare(a.kind, b.kind); c != 0 {
		return c
	}
	switch a.kind {
	case KindInt:
		return compareInts(a, b)
	case KindFloat:
		return cmp.Compare(math.Float64frombits(a.num), math.Float64frombits(b.num))
	case KindBool:
		return cmp.Compare(a.num, b.num)
	case KindString:
		return strings.Compare(a.str, b.str)
	case KindRec:
		if c := strings.Compare(a.str, b.str); c != 0 {
			return c
		}
		return Compare(a.rec, b.rec)
	}
	if c := slices.CompareFunc(a.elems, b.elems, Compare); c != 0 {
		return c
	}
	return slices.CompareFunc(a.vals, b.vals, Compare)
}

func compareInts(a, b *Value) int {
	if a.str == "" && b.str == "" {
		return cmp.Compare(int64(a.num), int64(b.num))
	}
	return a.bigInt().Cmp(b.bigInt())
}

// bigInt is the integer v as a big.Int.
func (v *Value) bigInt() *big.Int {
	if v.str == "" {
		return big.NewInt(int64(v.num))
	}
	i, _ := new(big.Int).SetString(v.str, 10)
	return i
}
