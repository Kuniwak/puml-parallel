package animation

import "github.com/Kuniwak/puml-parallel/v14/csdf/clause"

// Frame is a post split for people: the variables its conjuncts @eq(x', x),
// either way round, keep, and the rest of its conjuncts as ClauseText writes them (Rest) and a conjunct to
// a line (RestLines), those written back as the diagram spells them when a
// Display gives them (docs/NO_BUILTIN_SYNTAX.md, Display).
type Frame struct {
	Rest      string   `json:"rest"`
	RestLines []string `json:"rest_lines,omitempty"`
	Unchanged []string `json:"unchanged,omitempty"`
}

// FrameOf is post split into its Frame, conjuncts of nested ∧ included.
func FrameOf(post clause.And) Frame {
	unchanged, rest := SplitFrame(post)
	return Frame{Rest: ClauseText(rest), RestLines: ClauseLines(rest), Unchanged: unchanged}
}

// SplitFrame is post split as FrameOf splits it: the variables kept, and the
// rest of its conjuncts as a clause.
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

// FrameRow is a row a post's frame is shown in, without the words a front
// end labels it with.
type FrameRow struct {
	Kind  FrameRowKind
	Lines []string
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
