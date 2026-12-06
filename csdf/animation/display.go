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
	// Ends are the guards of the end edges out of each state, in the order
	// EndsFrom gives them.
	Ends map[string][][]string `json:"ends,omitempty"`
}

// EdgeLines are the clauses of an edge as Display shows them.
type EdgeLines struct {
	GuardLines []string `json:"guard_lines,omitempty"`
	PostFrame  Frame    `json:"post_frame"`
}

// DisplayOf is the Display of d, a diagram with its markers lifted: the
// lines of each guard, and of the rest of each post once its frame is read
// from it (SplitFrame), as spell writes them back in the language d
// records; the rest's text as ClauseText writes it, as the other texts of
// a view are. An error
// names the line of the clause spell cannot write back.
func DisplayOf(d *core.Diagram, spell core.Spell) (*Display, error) {
	at := func(f clause.And, role core.Role, line int) (clause.And, error) {
		written, err := spell(f, role, d.Language)
		if err != nil {
			return clause.And{}, fmt.Errorf("line %d: %w", line, err)
		}
		return written, nil
	}
	frame := func(post clause.And, line int) (Frame, error) {
		emptied, unchanged, rest := SplitFrame(post)
		written, err := at(rest, core.RolePost, line)
		if err != nil {
			return Frame{}, err
		}
		return Frame{Rest: ClauseText(rest), RestLines: ClauseLines(written), Emptied: emptied, Unchanged: unchanged}, nil
	}
	lines := func(guard clause.And, line int) ([]string, error) {
		written, err := at(guard, core.RoleGuard, line)
		if err != nil {
			return nil, err
		}
		return ClauseLines(written), nil
	}
	init, err := frame(d.InitPost, d.InitLine)
	if err != nil {
		return nil, err
	}
	out := &Display{InitPost: init}
	for _, s := range d.States {
		for _, e := range Outgoing(d, s) {
			guard, err := lines(e.Guard, e.Line)
			if err != nil {
				return nil, err
			}
			post, err := frame(e.Post, e.Line)
			if err != nil {
				return nil, err
			}
			if out.Edges == nil {
				out.Edges = map[string][]EdgeLines{}
			}
			out.Edges[s] = append(out.Edges[s], EdgeLines{GuardLines: guard, PostFrame: post})
		}
		for _, end := range EndsFrom(d, s) {
			guard, err := spell(end.Guard, core.RoleGuard, d.Language)
			if err != nil {
				return nil, err
			}
			if out.Ends == nil {
				out.Ends = map[string][][]string{}
			}
			out.Ends[s] = append(out.Ends[s], ClauseLines(guard))
		}
	}
	return out, nil
}

// Edge is the lines of the i-th edge out of state, as Outgoing numbers it.
func (d *Display) Edge(state string, i int) EdgeLines { return d.Edges[state][i] }

// End is the lines of the guard of the i-th end edge out of state, as
// EndsFrom numbers it.
func (d *Display) End(state string, i int) []string { return d.Ends[state][i] }

// Pending is the lines of the guard and the frame of the post of the edge p
// follows: no guard and the start edge's post when it follows none.
func (d *Display) Pending(p Pending) ([]string, Frame) {
	if p.Prev == nil {
		return nil, d.InitPost
	}
	edge := d.Edge(p.Prev.ID, p.Edge)
	return edge.GuardLines, edge.PostFrame
}
