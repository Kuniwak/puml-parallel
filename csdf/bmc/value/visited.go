package value

import "slices"

// State is a state of the walk: the values of its variables, in order.
type State []*Value

// Hash is a hash of s, equal for Equal states.
func (s State) Hash() uint64 { return HashOf(s...) }

// HashOf is a hash of vs in order, equal for values Equal in order: a key
// of what is keyed by values, as a state is.
func HashOf(vs ...*Value) uint64 {
	h := mix(uint64(len(vs)))
	for _, v := range vs {
		h = mix(h ^ v.hash)
	}
	return h
}

// Equal says whether s and t hold one value each, in order (Equal), so
// that states holding 1 and true are two states.
func (s State) Equal(t State) bool { return slices.EqualFunc(s, t, Equal) }

// Visited is the set of the states the walk has seen, each numbered by
// the order it was added in. It keeps a state's parts interned.
type Visited struct {
	in     *Interner
	states []State
	ids    Table[int]
}

// NewVisited is a Visited that has seen no state, interning by in.
func NewVisited(in *Interner) *Visited {
	return &Visited{in: in}
}

// Add adds s, and gives its number and whether it is new; a state seen
// before keeps the number it was given.
func (v *Visited) Add(s State) (int, bool) {
	if id, ok := v.ids.Get(s); ok {
		return id, false
	}
	kept := make(State, len(s))
	for i, x := range s {
		kept[i] = v.in.Intern(x)
	}
	id := len(v.states)
	v.states = append(v.states, kept)
	v.ids.Put(kept, id)
	return id, true
}

// Find gives the number of s and whether it was seen, adding nothing.
func (v *Visited) Find(s State) (int, bool) { return v.ids.Get(s) }

// At is the state numbered id, a copy of the caller's own.
func (v *Visited) At(id int) State { return slices.Clone(v.states[id]) }

// Len is the number of states seen.
func (v *Visited) Len() int { return len(v.states) }
