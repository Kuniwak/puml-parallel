package animation

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Frame is a post as a Display shows it: the variables it keeps
// (SplitFrame), and the rest of its conjuncts a conjunct to a line
// (RestLines), written back as the diagram spells them (SpellFrame,
// docs/NO_BUILTIN_SYNTAX.md, Display).
type Frame struct {
	RestLines []string `json:"rest_lines,omitempty"`
	Unchanged []string `json:"unchanged,omitempty"`
	// Rest is the rest's conjuncts, a line of RestLines each, with the
	// formulas each reads.
	Rest []core.Conjunct `json:"-"`
}

// SplitFrame is post split for people: the variables its conjuncts
// @eq(x', x), either way round, keep, and the rest of its conjuncts, those
// of nested ∧ included, as a clause.
func SplitFrame(post clause.And) (unchanged []string, rest clause.And) {
	for _, c := range clause.Flat(post) {
		b, ok := c.(clause.Builtin)
		switch {
		case ok && b.Op == clause.OpEq && keeps(b.Args[0], b.Args[1]):
			unchanged = append(unchanged, b.Args[0].(clause.Free).Name)
		default:
			rest.Conjuncts = append(rest.Conjuncts, c)
		}
	}
	return unchanged, rest
}

// SpellFrame is post split as SplitFrame splits it, its rest written back
// by spell as the language l records spells a post (docs/NO_BUILTIN_SYNTAX.md,
// Display).
func SpellFrame(post clause.And, spell core.Spell, l *core.Language) (unchanged []string, rest clause.And, err error) {
	unchanged, rest = SplitFrame(post)
	rest, err = spell(rest, core.RolePost, l)
	return unchanged, rest, err
}

// ShowFrame is post split as SplitFrame splits it, its rest shown by show
// as the language l records shows a post (docs/NO_BUILTIN_SYNTAX.md,
// Display).
func ShowFrame(post clause.And, show core.Show, l *core.Language) (unchanged []string, rest []core.Conjunct, err error) {
	unchanged, r := SplitFrame(post)
	rest, err = show(r, core.RolePost, l)
	return unchanged, rest, err
}

// keeps says whether a and b are x and x', either way round.
func keeps(a, b clause.Term) bool {
	x, ok1 := a.(clause.Free)
	y, ok2 := b.(clause.Free)
	return ok1 && ok2 && x.Name == y.Name && x.Primed != y.Primed
}

// FrameRowKind is what a row of a post's frame shows.
type FrameRowKind int

const (
	// RowRest shows the rest of the post, a conjunct to a line.
	RowRest FrameRowKind = iota
	// RowKept shows the variables the post keeps, one to a line.
	RowKept
)

// MarshalText writes k as JSON names it: rest or kept.
func (k FrameRowKind) MarshalText() ([]byte, error) {
	switch k {
	case RowRest:
		return []byte("rest"), nil
	case RowKept:
		return []byte("kept"), nil
	}
	return nil, fmt.Errorf("animation.FrameRowKind: no name for %d", int(k))
}

// FrameRow is a row a post's frame is shown in, without the words a front
// end labels it with.
type FrameRow struct {
	Kind  FrameRowKind `json:"kind"`
	Lines []string     `json:"lines,omitempty"`
}

// MarshalJSON writes f with its Rows, for a front end to lay f out as
// every display tool does without deciding the layout itself.
func (f Frame) MarshalJSON() ([]byte, error) {
	type plain Frame
	return json.Marshal(struct {
		plain
		Rows []FrameRow `json:"rows"`
	}{plain(f), f.Rows()})
}

// Rows are the rows every display tool shows f in
// (docs/NO_BUILTIN_SYNTAX.md, Display): the rest, then the variables kept
// when there are any; the rest is left out when it is empty and the kept
// row follows.
func (f Frame) Rows() []FrameRow {
	if len(f.Unchanged) == 0 {
		return []FrameRow{{Kind: RowRest, Lines: f.RestLines}}
	}
	kept := FrameRow{Kind: RowKept, Lines: f.Unchanged}
	if len(f.RestLines) == 0 {
		return []FrameRow{kept}
	}
	return []FrameRow{{Kind: RowRest, Lines: f.RestLines}, kept}
}
