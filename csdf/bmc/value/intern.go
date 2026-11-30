package value

import "sync/atomic"

// Interner gives each value back as the one equal to it that it gave
// before, all the way down: the values it gives share the parts they have
// in common instead of a copy each. A scalar is given back as it is. An
// Interner is for one goroutine at a time.
type Interner struct {
	id   uint32
	kept map[uint64][]*Value
}

var interners atomic.Uint32

// NewInterner is an Interner that has kept nothing yet.
func NewInterner() *Interner {
	return &Interner{id: interners.Add(1), kept: map[uint64][]*Value{}}
}

// Intern is the value equal to v that in kept, built of kept parts.
func (in *Interner) Intern(v *Value) *Value {
	if v.kind < KindTuple || v.kept == in.id {
		return v
	}
	bucket := in.kept[v.hash]
	for _, k := range bucket {
		if Equal(k, v) {
			return k
		}
	}
	k := in.built(v)
	in.kept[v.hash] = append(bucket, k)
	return k
}

// built is a copy of v made of kept parts. Its hash and the order of its
// parts are v's, its parts being equal to v's.
func (in *Interner) built(v *Value) *Value {
	k := *v
	k.kept = in.id
	k.elems = in.internAll(v.elems)
	k.vals = in.internAll(v.vals)
	if v.rec != nil {
		k.rec = in.Intern(v.rec)
	}
	return &k
}

func (in *Interner) internAll(vs []*Value) []*Value {
	if vs == nil {
		return nil
	}
	out := make([]*Value, len(vs))
	for i, x := range vs {
		out[i] = in.Intern(x)
	}
	return out
}
