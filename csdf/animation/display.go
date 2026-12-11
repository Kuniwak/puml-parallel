package animation

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Display is how a front end shows the clauses of a diagram
// (docs/NO_BUILTIN_SYNTAX.md, Display): each a conjunct to a line, written
// back as the diagram spells it, a post's frame read apart.
type Display struct {
	// InitPost is the start edge's post.
	InitPost Frame `json:"init_post"`
	// Edges are the clauses of the edges out of each state, in the order
	// Outgoing gives them.
	Edges map[string][]EdgeLines `json:"edges,omitempty"`
}

// EdgeLines are the clauses of an edge as Display shows them.
type EdgeLines struct {
	GuardLines []string `json:"guard_lines,omitempty"`
	PostFrame  Frame    `json:"post_frame"`
	// Guard is the guard's conjuncts, a line of GuardLines each, with the
	// formulas each reads.
	Guard []core.Conjunct `json:"-"`
}

// DisplayOf is the Display of d, a diagram with its markers lifted, whose
// clauses show shows in the language d records: the lines of each guard,
// and of the rest of each post (ShowFrame), a conjunct to a line. An error
// names where the clause show cannot show was drawn (core.Where).
func DisplayOf(d *core.Diagram, show core.Show) (*Display, error) {
	lines := func(c clause.And, role core.Role, drawn []core.Position) ([]core.Conjunct, error) {
		shown, err := show(c, role, d.Language)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", core.Where(drawn), err)
		}
		return shown, nil
	}
	frame := func(post clause.And, drawn []core.Position) (Frame, error) {
		unchanged, rest, err := ShowFrame(post, show, d.Language)
		if err != nil {
			return Frame{}, fmt.Errorf("%s: %w", core.Where(drawn), err)
		}
		return Frame{RestLines: ShownLines(rest), Unchanged: unchanged, Rest: rest}, nil
	}
	init, err := frame(d.InitPost, d.InitDrawn)
	if err != nil {
		return nil, err
	}
	out := &Display{InitPost: init}
	for _, s := range d.States {
		for _, e := range Outgoing(d, s) {
			guard, err := lines(e.Guard, core.RoleGuard, e.Drawn)
			if err != nil {
				return nil, err
			}
			post, err := frame(e.Post, e.Drawn)
			if err != nil {
				return nil, err
			}
			if out.Edges == nil {
				out.Edges = map[string][]EdgeLines{}
			}
			out.Edges[s] = append(out.Edges[s], EdgeLines{GuardLines: ShownLines(guard), PostFrame: post, Guard: guard})
		}
	}
	return out, nil
}

// Edge is the lines of the i-th edge out of state, as Outgoing numbers it.
func (d *Display) Edge(state string, i int) EdgeLines { return d.Edges[state][i] }

// Pending is the lines of the guard and the frame of the post of the edge p
// follows: no guard and the start edge's post when it follows none.
func (d *Display) Pending(p Pending) ([]string, Frame) {
	if p.Prev == nil {
		return nil, d.InitPost
	}
	edge := d.Edge(p.Prev.ID, p.Edge)
	return edge.GuardLines, edge.PostFrame
}

// ShownLines are the lines conjuncts are shown on, a conjunct's Shown to
// each (ClauseText).
func ShownLines(conjuncts []core.Conjunct) []string {
	if len(conjuncts) == 0 {
		return nil
	}
	lines := make([]string, len(conjuncts))
	for i, c := range conjuncts {
		lines[i] = ClauseText(c.Shown)
	}
	return lines
}
