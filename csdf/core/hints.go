package core

import (
	"fmt"
	"strings"
)

// Hints are the author's statements about an edge's post in
// next-state-func mode, read from the edge's hint lines
// (docs/NEXT_STATE_FUNCTIONS.md, Hints are data of the edge): Unchanged,
// the state variables every returned state holds as before the step;
// Copies, each a variable every returned state holds as another held it
// before; Reads, per state variable after the step, the holes its value
// depends on and no other. A Hints holding none is the zero Hints.
type Hints struct {
	Unchanged []string
	Copies    []HintCopy
	Reads     []HintRead
}

// HintCopy says every returned state holds as To the value From had
// before the step.
type HintCopy struct{ To, From string }

// HintRead says the value of the state variable Key after the step depends
// on the holes Holes and no other.
type HintRead struct {
	Key   string
	Holes []string
}

// IsEmpty says whether h holds no hint.
func (h Hints) IsEmpty() bool {
	return len(h.Unchanged) == 0 && len(h.Copies) == 0 && len(h.Reads) == 0
}

// Renamed is h with each state variable it names renamed by v and each
// hole of its reads by hole, as a composing tool renames the edge's post
// (docs/NEXT_STATE_FUNCTIONS.md, Hints are data of the edge).
func (h Hints) Renamed(v, hole func(string) string) Hints {
	var out Hints
	for _, x := range h.Unchanged {
		out.Unchanged = append(out.Unchanged, v(x))
	}
	for _, c := range h.Copies {
		out.Copies = append(out.Copies, HintCopy{To: v(c.To), From: v(c.From)})
	}
	for _, r := range h.Reads {
		read := HintRead{Key: v(r.Key)}
		for _, x := range r.Holes {
			read.Holes = append(read.Holes, hole(x))
		}
		out.Reads = append(out.Reads, read)
	}
	return out
}

// FieldOf is the renaming that names a state variable v of an instance of
// the map m as m.v, the name its hints give it on a promoted edge
// (docs/NEXT_STATE_FUNCTIONS.md, Hints under promotion).
func FieldOf(m string) func(string) string {
	return func(v string) string { return m + "." + v }
}

// FieldName is v when x is FieldOf(m)(v), naming a field v of an instance
// of the map m; ok is false when x names no field of m.
func FieldName(m, x string) (v string, ok bool) {
	v, ok = strings.CutPrefix(x, FieldOf(m)(""))
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

// Joined are the hints of each of hs, in order.
func Joined(hs ...Hints) Hints {
	var out Hints
	for _, h := range hs {
		out.Unchanged = append(out.Unchanged, h.Unchanged...)
		out.Copies = append(out.Copies, h.Copies...)
		out.Reads = append(out.Reads, h.Reads...)
	}
	return out
}

// Same is the renaming that keeps every name.
func Same(x string) string { return x }

// Renaming is rename as a function of names, a name it does not hold kept.
func Renaming(rename map[string]string) func(string) string {
	return func(x string) string {
		if to, ok := rename[x]; ok {
			return to
		}
		return x
	}
}

// OneHints are the hints of the one of hs holding any, the zero Hints when
// none does. Two or more, which a composition of hinted edges gives, are
// an error: they are kept apart by the names S6′ of #512 gives.
func OneHints(hs ...Hints) (Hints, error) {
	var out Hints
	n := 0
	for _, h := range hs {
		if !h.IsEmpty() {
			out = h
			n++
		}
	}
	if n > 1 {
		return Hints{}, fmt.Errorf("the hints of %d next-state functions on one edge are not written yet", n)
	}
	return out, nil
}
