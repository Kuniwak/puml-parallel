package rendering

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Error is a diagram the tools cannot read or write through a glue: a
// language it records that is not the glue's, a marker the glue spells
// wrongly or the tools do not read, or a glue that failed. A composing
// tool stops on it with exit 2 (docs/NO_BUILTIN_SYNTAX.md).
type Error struct{ Err error }

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// ClauseError is a clause a tool cannot write through its glue, Err saying
// why: Place is the edge it stands on, as a diagram writes the edge, or
// the start edge or an end edge; Role is the clause's role on it, and
// Clause the clause as the tools print it.
type ClauseError struct {
	Place  string
	Role   core.Role
	Clause string
	Err    error
}

func (e *ClauseError) Error() string {
	return fmt.Sprintf("the %s %q of %s: %s", e.Role, e.Clause, e.Place, deepest(e.Err).Error())
}

// deepest is the error err wraps last, the one saying why without the
// context of the packages it passed.
func deepest(err error) error {
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return err
		}
		err = inner
	}
}

func (e *ClauseError) Unwrap() error { return e.Err }

// UserFacing makes the place and the clause part of what a user is shown
// (usererr.UserFacing).
func (e *ClauseError) UserFacing() {}

// LiftWith reads a clause f of role, in a diagram recording the language
// recorded, through g: f with every atom holding a marker read as the
// conjuncts the builtins of the same constructs give. A recorded language
// other than g's, and a marker in a diagram recording none, are an *Error,
// as is every failure to lift.
func LiftWith(g Glue) core.Lift {
	return func(f clause.And, role core.Role, recorded *core.Language) (core.Lifted, error) {
		out, _, err := liftClause(g, f, role, recorded)
		if err != nil {
			return core.Lifted{}, &Error{err}
		}
		return out, nil
	}
}

// Mark is d with each of its clauses spelled as one atom by g, its
// builtins and ∃ as markers and its conjunction as g's (spelled), recording
// g's language, and the post mode predicate when it holds an input
// function, which a marker then spells. A post holding an apply with hints
// is that atom in an apply holding them, which a writer writes as the
// edge's lines (keepHints). A clause g does not read back so,
// one holding an atom of another language, is an *Error.
func Mark(d *core.Diagram, g Glue) (*core.Diagram, error) {
	l := g.Language()
	// mark is f written; an error names place, where f stands.
	mark := func(f clause.And, role core.Role, place string) (clause.And, error) {
		out, err := WriteClause(g, f, role)
		if err == nil && role == core.RolePost {
			out, err = keepHints(out, f)
		}
		if err != nil {
			text, perr := clause.Print(f)
			if perr != nil {
				return clause.And{}, &Error{errors.Join(err, perr)}
			}
			return clause.And{}, &Error{&ClauseError{Place: place, Role: role, Clause: text, Err: err}}
		}
		return out, nil
	}
	out := *d
	var err error
	if out.InitPost, err = mark(d.InitPost, core.RolePost, "the start edge"); err != nil {
		return nil, fmt.Errorf("rendering.Mark: %w", err)
	}
	out.Edges = slices.Clone(d.Edges)
	for i, e := range d.Edges {
		if len(clause.InputFunctions(e.Guard)) > 0 {
			out.PostMode = core.PostModePredicate
		}
		edge := fmt.Sprintf("%s --> %s : %s", e.Src, e.Dst, e.Event.Label())
		if out.Edges[i].Guard, err = mark(e.Guard, core.RoleGuard, edge); err != nil {
			return nil, fmt.Errorf("rendering.Mark: %w", err)
		}
		if out.Edges[i].Post, err = mark(e.Post, core.RolePost, edge); err != nil {
			return nil, fmt.Errorf("rendering.Mark: %w", err)
		}
	}
	out.Ends = slices.Clone(d.Ends)
	out.Language = &l
	return &out, nil
}

// keepHints is marked, the one atom WriteClause made of post, in an apply
// holding the keys and the hints of the apply post holds, at its top or in the body of
// a next-state term (clause.HintedApplies), as it is when post holds none.
// Two applies holding hints, which a composition gives, are not written
// yet.
func keepHints(marked, post clause.And) (clause.And, error) {
	hinted := clause.HintedApplies(post)
	switch len(hinted) {
	case 0:
		return marked, nil
	case 1:
		a, ok := marked.Conjuncts[0].(clause.Atom)
		if len(marked.Conjuncts) != 1 || !ok {
			return clause.And{}, fmt.Errorf("a post holding hints written as %#v, not one atom", marked)
		}
		h := hinted[0]
		return clause.AndOf(clause.Apply{Post: a, Out: h.Out, Unchanged: h.Unchanged, Copies: h.Copies, Reads: h.Reads}), nil
	}
	return clause.And{}, fmt.Errorf("the hints of %d next-state functions on one edge are not written yet", len(hinted))
}

// Composing is how a composing tool reads its operands' clauses and writes
// the clauses of what it composes: Lift reads a clause (coreio.Lift),
// Language is the language the result of the operands ds records,
// refusing operands it cannot compose, Write is the result d to print,
// recording the language l, and WriteJSON the result as core.MarshalDiagram
// prints it, raw, to print: the lifted clauses, which a program reads
// without a glue.
type Composing struct {
	Lift      core.Lift
	Language  func(ds []*core.Diagram) (*core.Language, error)
	Write     func(d *core.Diagram, l *core.Language) (*core.Diagram, error)
	WriteJSON func(raw []byte) ([]byte, error)
}

// ComposingWith composes through g: it lifts the operands' markers and
// conjunctions, refuses
// an operand recording another language, and writes every construct as a
// marker of g, recording g's language; its JSON holds the clauses lifted,
// a let as its body with each bound hole hinted, recording g's language.
func ComposingWith(g Glue) Composing {
	return Composing{
		// What a composing tool writes records g's language, so it reads
		// its operands' conjunctions as their conjuncts.
		Lift: LiftWith(g),
		Language: func(ds []*core.Diagram) (*core.Language, error) {
			for _, d := range ds {
				if err := Recorded(d.Language, g); err != nil {
					return nil, &Error{err}
				}
			}
			l := g.Language()
			return &l, nil
		},
		Write:     func(d *core.Diagram, _ *core.Language) (*core.Diagram, error) { return Mark(d, g) },
		WriteJSON: func(raw []byte) ([]byte, error) { return raw, nil },
	}
}
