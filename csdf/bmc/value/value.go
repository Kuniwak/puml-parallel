package value

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"iter"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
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
	KindInstance
)

// Value is an immutable value of the checker's model.
type Value struct {
	kind  Kind
	kept  *Interner // the Interner that kept v; nil for none
	hash  uint64
	num   uint64   // a truth value's 0 or 1, an int64's bits, a float's bits
	str   string   // a string's text, a big integer's decimal text, a rec's state
	elems []*Value // a tuple's or a set's elements, a map's keys; an instance's set of views it is at and set of views
	vals  []*Value // a map's values, vals[i] that of elems[i]
	rec   *Value   // a rec's or an instance's fields
	order []int    // a map's keys or a set's elements in the order it was built, as indices into elems; nil for the order of elems
}

// Null is the value null.
var Null = hashed(&Value{kind: KindNull})

// LeftOut is the value the walk keeps for a variable the cone of influence
// leaves out: one value, whatever the variable held.
var LeftOut = hashed(&Value{kind: KindLeftOut})

// Bool is the truth value b.
func Bool(b bool) *Value {
	if b {
		return trueValue
	}
	return falseValue
}

var (
	trueValue  = hashed(&Value{kind: KindBool, num: 1})
	falseValue = hashed(&Value{kind: KindBool})
)

// Int is the integer i.
func Int(i int64) *Value { return hashed(&Value{kind: KindInt, num: uint64(i)}) }

// BigInt is the integer i, of any size. One that fits an int64 is Int of
// it; a larger one is held as its decimal text, so that equal integers
// have equal parts.
func BigInt(i *big.Int) *Value {
	if i.IsInt64() {
		return Int(i.Int64())
	}
	return hashed(&Value{kind: KindInt, str: i.String()})
}

// Float is the float f, its zero unsigned: negative zero is zero
// (docs/CLAUSE_DESIGN.md, Literals). NaN and the infinities are no values.
func Float(f float64) (*Value, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil, fmt.Errorf("value.Float: %v is no value: a float is finite", f)
	}
	return hashed(&Value{kind: KindFloat, num: math.Float64bits(f + 0.0)}), nil
}

// String is the string s.
func String(s string) *Value { return hashed(&Value{kind: KindString, str: s}) }

// Tuple is the tuple of elems, in order.
func Tuple(elems ...*Value) *Value {
	return hashed(&Value{kind: KindTuple, elems: slices.Clone(elems)})
}

// Set is the set of elems, each kept once, in the place it was first
// given (Members). Its elements are told apart by kind, as values are
// (Equal).
func Set(elems ...*Value) *Value {
	type placed struct {
		v  *Value
		at int
	}
	es := make([]placed, len(elems))
	for i, e := range elems {
		es[i] = placed{e, i}
	}
	slices.SortStableFunc(es, func(a, b placed) int { return Compare(a.v, b.v) })
	s := &Value{kind: KindSet, elems: make([]*Value, 0, len(es))}
	var firsts []int
	for i, e := range es {
		if i > 0 && Equal(e.v, es[i-1].v) {
			continue
		}
		s.elems = append(s.elems, e.v)
		firsts = append(firsts, e.at)
	}
	order := make([]int, len(firsts))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return firsts[a] - firsts[b] })
	s.order = ordered(order)
	return hashed(s)
}

// Entry is an entry of a map: a key and its value.
type Entry struct {
	Key, Val *Value
}

// Map is the map of entries, a key's value the last given for it, a key
// in the place it was first given (InOrder). Its keys are told apart by
// kind, as values are (Equal).
func Map(entries ...Entry) *Value {
	type placed struct {
		Entry
		at int
	}
	es := make([]placed, len(entries))
	for i, e := range entries {
		es[i] = placed{e, i}
	}
	slices.SortStableFunc(es, func(a, b placed) int { return Compare(a.Key, b.Key) })
	m := &Value{kind: KindMap, elems: make([]*Value, 0, len(es)), vals: make([]*Value, 0, len(es))}
	var firsts []int
	first := -1
	for i, e := range es {
		if first < 0 {
			first = e.at
		}
		if i+1 < len(es) && Equal(e.Key, es[i+1].Key) {
			continue
		}
		m.elems = append(m.elems, e.Key)
		m.vals = append(m.vals, e.Val)
		firsts = append(firsts, first)
		first = -1
	}
	order := make([]int, len(firsts))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return firsts[a] - firsts[b] })
	m.order = ordered(order)
	return hashed(m)
}

// ordered is order, or nil when it is the order of the keys.
func ordered(order []int) []int {
	for i, j := range order {
		if i != j {
			return order
		}
	}
	return nil
}

// orderOf is the order the map or set m was built in.
func (m *Value) orderOf() []int {
	if m.order != nil {
		return m.order
	}
	out := make([]int, len(m.elems))
	for i := range out {
		out[i] = i
	}
	return out
}

// Get is the value of key in the map m, and whether m has key.
func (m *Value) Get(key *Value) (*Value, bool) {
	i, ok := m.find("Get", key)
	if !ok {
		return nil, false
	}
	return m.vals[i], true
}

// GetString is the value of the key String(name) in the map m, and
// whether m has it, found without building the key.
func (m *Value) GetString(name string) (*Value, bool) {
	must(m, "GetString", KindMap)
	i, ok := slices.BinarySearchFunc(m.elems, name, func(e *Value, name string) int {
		if c := cmp.Compare(e.kind, KindString); c != 0 {
			return c
		}
		return strings.Compare(e.str, name)
	})
	if !ok {
		return nil, false
	}
	return m.vals[i], true
}

// Set is the map m with key's value val; m is left as it is.
func (m *Value) Set(key, val *Value) *Value {
	i, ok := m.find("Set", key)
	n := &Value{kind: KindMap}
	if ok {
		n.elems = m.elems
		n.vals = slices.Clone(m.vals)
		n.vals[i] = val
		n.order = m.order
		return hashed(n)
	}
	n.elems = slices.Insert(slices.Clone(m.elems), i, key)
	n.vals = slices.Insert(slices.Clone(m.vals), i, val)
	order := make([]int, 0, len(n.elems))
	for _, j := range m.orderOf() {
		if j >= i {
			j++
		}
		order = append(order, j)
	}
	n.order = ordered(append(order, i))
	return hashed(n)
}

// Without is the map m without key; m is left as it is.
func (m *Value) Without(key *Value) *Value {
	i, ok := m.find("Without", key)
	if !ok {
		return m
	}
	order := make([]int, 0, len(m.elems)-1)
	for _, j := range m.orderOf() {
		switch {
		case j > i:
			order = append(order, j-1)
		case j < i:
			order = append(order, j)
		}
	}
	return hashed(&Value{kind: KindMap,
		elems: slices.Delete(slices.Clone(m.elems), i, i+1),
		vals:  slices.Delete(slices.Clone(m.vals), i, i+1),
		order: ordered(order)})
}

// InOrder are the entries of the map m in the order it was built: each key
// in the place it was first given, a key set anew last, as csdfirbmc's
// FrozenMap keeps them. The order is no part of the value (Equal).
func (m *Value) InOrder() iter.Seq2[*Value, *Value] {
	must(m, "InOrder", KindMap)
	return func(yield func(*Value, *Value) bool) {
		for _, i := range m.orderOf() {
			if !yield(m.elems[i], m.vals[i]) {
				return
			}
		}
	}
}

// Entries are the entries of the map m, in the order of their keys
// (Compare).
func (m *Value) Entries() iter.Seq2[*Value, *Value] {
	must(m, "Entries", KindMap)
	return func(yield func(*Value, *Value) bool) {
		for i, k := range m.elems {
			if !yield(k, m.vals[i]) {
				return
			}
		}
	}
}

// find is the index of key among the keys of the map m, or where it would
// go, and whether m has it, for the reader what.
func (m *Value) find(what string, key *Value) (int, bool) {
	must(m, what, KindMap)
	return slices.BinarySearchFunc(m.elems, key, Compare)
}

// Rec is an instance of a family: the state of its local diagram and the
// map of its fields. The state is a position, not a value
// (docs/CLAUSE_DESIGN.md, control state).
func Rec(state string, fields *Value) *Value {
	if fields == nil || fields.kind != KindMap {
		panic(fmt.Sprintf("value.Rec: the fields of a rec are a map, not %v", fields))
	}
	return hashed(&Value{kind: KindRec, str: state, rec: fields})
}

// Instance is an instance of a family as a glue sees it: the map of the
// fields it observes, the views it is at, at, and every view of its family,
// views (docs/PROMOTION.md, Observations).
func Instance(fields *Value, at, views []string) *Value {
	if fields == nil || fields.kind != KindMap {
		panic(fmt.Sprintf("value.Instance: the fields of an instance are a map, not %v", fields))
	}
	return hashed(&Value{kind: KindInstance, rec: fields, elems: []*Value{stringSet(at), stringSet(views)}})
}

func stringSet(ss []string) *Value {
	vs := make([]*Value, len(ss))
	for i, s := range ss {
		vs[i] = String(s)
	}
	return Set(vs...)
}

// Views are the views the instance v is at, and every view of its family,
// each sorted.
func (v *Value) Views() (at, views []string) {
	must(v, "Views", KindInstance)
	strs := func(set *Value) []string {
		var out []string
		for e := range set.Elems() {
			out = append(out, e.Str())
		}
		return out
	}
	return strs(v.elems[0]), strs(v.elems[1])
}

// State is the state of the rec v.
func (v *Value) State() string {
	must(v, "State", KindRec)
	return v.str
}

// Fields is the map of the fields of the rec or the instance v.
func (v *Value) Fields() *Value {
	must(v, "Fields", KindRec, KindInstance)
	return v.rec
}

// Kind is the kind of v.
func (v *Value) Kind() Kind { return v.kind }

// Truth is the truth value v.
func (v *Value) Truth() bool {
	must(v, "Truth", KindBool)
	return v.num == 1
}

// Float64 is the float v.
func (v *Value) Float64() float64 {
	must(v, "Float64", KindFloat)
	return math.Float64frombits(v.num)
}

// Str is the text of the string v.
func (v *Value) Str() string {
	must(v, "Str", KindString)
	return v.str
}

// Elems are the elements of a tuple, in order, or of a set, in their order
// (Compare).
func (v *Value) Elems() iter.Seq[*Value] {
	must(v, "Elems", KindTuple, KindSet)
	return slices.Values(v.elems)
}

// Members are the elements of a tuple, in order, or of a set, in the
// order it was built: each in the place it was first given, as csdfirbmc's
// FrozenSet keeps them. The order is no part of the value (Equal).
func (v *Value) Members() iter.Seq[*Value] {
	must(v, "Members", KindTuple, KindSet)
	return func(yield func(*Value) bool) {
		for _, i := range v.orderOf() {
			if !yield(v.elems[i]) {
				return
			}
		}
	}
}

// Elem is the element of the tuple v at index i.
func (v *Value) Elem(i int) *Value {
	must(v, "Elem", KindTuple)
	return v.elems[i]
}

// Len is the number of elements of a tuple or a set, or of entries of a
// map.
func (v *Value) Len() int {
	must(v, "Len", KindTuple, KindSet, KindMap)
	return len(v.elems)
}

// Hash is a hash of v, equal for Equal values and the same in every run.
func (v *Value) Hash() uint64 { return v.hash }

// hashed is v with its hash, computed from its parts, which have theirs.
func hashed(v *Value) *Value {
	h := mix(uint64(v.kind)+1) ^ mix(v.num)
	if v.str != "" {
		f := fnv.New64a()
		f.Write([]byte(v.str))
		h = mix(h ^ f.Sum64())
	}
	for i, e := range v.elems {
		h = mix(h ^ e.hash)
		if v.vals != nil {
			h = mix(h ^ v.vals[i].hash)
		}
	}
	if v.rec != nil {
		h = mix(h ^ v.rec.hash)
	}
	v.hash = h
	return v
}

// mix scrambles the bits of x (the finalizer of SplitMix64).
func mix(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

// Equal says whether a and b are one value: of one kind, with equal parts.
func Equal(a, b *Value) bool {
	if a == b {
		return true
	}
	if a.hash != b.hash {
		return false
	}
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
		return cmp.Compare(a.Float64(), b.Float64())
	case KindBool:
		return cmp.Compare(a.num, b.num)
	case KindString:
		return strings.Compare(a.str, b.str)
	case KindRec:
		if c := strings.Compare(a.str, b.str); c != 0 {
			return c
		}
		return Compare(a.rec, b.rec)
	case KindInstance:
		if c := Compare(a.rec, b.rec); c != 0 {
			return c
		}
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
	return a.BigInt().Cmp(b.BigInt())
}

// BigInt is the integer v as a big.Int of its own.
func (v *Value) BigInt() *big.Int {
	must(v, "BigInt", KindInt)
	if v.str == "" {
		return big.NewInt(int64(v.num))
	}
	i, _ := new(big.Int).SetString(v.str, 10)
	return i
}

// String is v as its kind reads: a float with a point, a string quoted, a
// tuple in parentheses, a set and a map in braces (the empty set as
// set()), a rec as Rec(state, fields).
func (v *Value) String() string {
	switch v.kind {
	case KindNull:
		return "null"
	case KindLeftOut:
		return "left out"
	case KindBool:
		return strconv.FormatBool(v.Truth())
	case KindInt:
		return v.BigInt().String()
	case KindFloat:
		return clause.CanonicalFloat(v.Float64())
	case KindString:
		return strconv.Quote(v.str)
	case KindTuple:
		return "(" + joined(v.elems, (*Value).String) + ")"
	case KindSet:
		if len(v.elems) == 0 {
			return "set()"
		}
		return "{" + joined(v.elems, (*Value).String) + "}"
	case KindMap:
		return "{" + joined(v.elems, func(k *Value) string {
			val, _ := v.Get(k)
			return k.String() + ": " + val.String()
		}) + "}"
	case KindInstance:
		at, _ := v.Views()
		return "Instance(" + v.rec.String() + ", at=" + strings.Join(at, ", ") + ")"
	}
	return "Rec(" + v.str + ", " + v.rec.String() + ")"
}

func joined(vs []*Value, text func(*Value) string) string {
	parts := make([]string, len(vs))
	for i, x := range vs {
		parts[i] = text(x)
	}
	return strings.Join(parts, ", ")
}

// must panics unless v is of one of kinds: what reads a value of those
// kinds alone, and reading another is a mistake of the caller.
//
// The message formats a clone of kinds, not kinds: formatting a slice lets
// it escape, which would move the variadic slice of every caller to the
// heap, though a reader of the right kind never panics. Cloned only on
// the panic, kinds stays on the caller's stack.
func must(v *Value, what string, kinds ...Kind) {
	if !slices.Contains(kinds, v.kind) {
		panic(fmt.Sprintf("value: %s reads a value of kind %v, not %v", what, slices.Clone(kinds), v.kind))
	}
}

var kindNames = [...]string{
	KindNull: "null", KindBool: "bool", KindInt: "int", KindFloat: "float", KindString: "string",
	KindLeftOut: "left out", KindTuple: "tuple", KindSet: "set", KindMap: "map", KindRec: "rec", KindInstance: "instance",
}

// String is the name of the kind k.
func (k Kind) String() string { return kindNames[k] }
