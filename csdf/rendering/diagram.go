package rendering

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
)

// Error is a diagram the tools cannot read or write through a glue: a
// language it records that is not the glue's, a marker the glue spells
// wrongly or the tools do not read, or a glue that failed. A composing
// tool stops on it with exit 2 (docs/NO_BUILTIN_SYNTAX.md).
type Error struct{ Err error }

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// LiftWith reads a clause f of role, in a diagram recording the language
// recorded, through g: f with every atom holding a marker read as the
// conjuncts the builtins of the same constructs give. A recorded language
// other than g's, and a marker in a diagram recording none, are an *Error,
// as is every failure to lift.
func LiftWith(g Glue) func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
	return func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
		if err := Recorded(recorded, g); err != nil {
			return clause.And{}, &Error{err}
		}
		avoid := map[string]bool{}
		for _, v := range clause.FreeVars(f) {
			avoid[v.Name] = true
		}
		out, _, err := (&lifter{glue: g, recorded: recorded != nil, avoid: avoid}).clause(f, role)
		if err != nil {
			return clause.And{}, &Error{err}
		}
		return out, nil
	}
}

// Language is the language a composition of ds records: the one language
// they record, nil when none records any. Two operands recording different
// languages are an *Error.
func Language(ds []*core.Diagram) (*core.Language, error) {
	var l *core.Language
	for _, d := range ds {
		switch {
		case d.Language == nil:
		case l == nil:
			l = d.Language
		case *l != *d.Language:
			return nil, &Error{fmt.Errorf("an operand records the language %s %s, but another records %s %s", d.Language.Name, d.Language.Version, l.Name, l.Version)}
		}
	}
	return l, nil
}

// Mark is d with every builtin and ∃ of its clauses spelled as a marker
// atom by g, recording g's language, and the post mode predicate when it
// holds an input function, which a marker then spells.
func Mark(d *core.Diagram, g Glue) (*core.Diagram, error) {
	avoid := map[string]bool{}
	clauses := []clause.And{d.InitPost}
	for _, e := range d.Edges {
		clauses = append(clauses, e.Guard, e.Post)
	}
	for _, e := range d.Ends {
		clauses = append(clauses, e.Guard)
	}
	for _, f := range clauses {
		for _, v := range clause.FreeVars(f) {
			avoid[v.Name] = true
		}
	}
	m := &marker{glue: g, avoid: avoid}
	mark := func(f clause.And, role core.Role) (clause.And, error) {
		out, _, err := m.clause(f, role)
		if err != nil {
			return clause.And{}, &Error{err}
		}
		return out, nil
	}
	out := *d
	var err error
	if out.InitPost, err = mark(d.InitPost, core.RolePost); err != nil {
		return nil, fmt.Errorf("rendering.Mark: the start edge: %w", err)
	}
	out.Edges = slices.Clone(d.Edges)
	for i, e := range d.Edges {
		if len(clause.InputFunctions(e.Guard)) > 0 {
			out.PostModePredicate = true
		}
		if out.Edges[i].Guard, err = mark(e.Guard, core.RoleGuard); err != nil {
			return nil, fmt.Errorf("rendering.Mark: %s --> %s: %w", e.Src, e.Dst, err)
		}
		if out.Edges[i].Post, err = mark(e.Post, core.RolePost); err != nil {
			return nil, fmt.Errorf("rendering.Mark: %s --> %s: %w", e.Src, e.Dst, err)
		}
	}
	out.Ends = slices.Clone(d.Ends)
	for i, e := range d.Ends {
		if out.Ends[i].Guard, err = mark(e.Guard, core.RoleGuard); err != nil {
			return nil, fmt.Errorf("rendering.Mark: the end edge from %s: %w", e.Src, err)
		}
	}
	l := g.Language()
	out.Language = &l
	return &out, nil
}

// Composing is how a composing tool reads its operands' clauses and writes
// the clauses of what it composes: Lift reads a clause (coreio.Lift),
// Language is the language the result of the operands ds records,
// refusing operands it cannot compose, Write is the result d to print,
// recording the language l, and WriteJSON the result as core.MarshalDiagram
// prints it, raw, to print.
type Composing struct {
	Lift      func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error)
	Language  func(ds []*core.Diagram) (*core.Language, error)
	Write     func(d *core.Diagram, l *core.Language) (*core.Diagram, error)
	WriteJSON func(raw []byte) ([]byte, error)
}

// ComposingWith composes through g: it lifts the operands' markers, refuses
// an operand recording another language, and writes every construct as a
// marker of g, recording g's language.
func ComposingWith(g Glue) Composing {
	return Composing{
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
		Write: func(d *core.Diagram, _ *core.Language) (*core.Diagram, error) { return Mark(d, g) },
		WriteJSON: func(raw []byte) ([]byte, error) {
			out, err := Marked(raw, g)
			if err != nil {
				return nil, &Error{err}
			}
			return out, nil
		},
	}
}

// ComposingWithoutGlue composes as the tools did before glues spelled
// constructs: it reads every atom as written, a marker as an opaque atom,
// writes the builtins in the tools' own syntax, and carries the language
// the operands record through, refusing operands recording two.
var ComposingWithoutGlue = Composing{
	Lift:     func(f clause.And, _ core.Role, _ *core.Language) (clause.And, error) { return f, nil },
	Language: Language,
	Write: func(d *core.Diagram, l *core.Language) (*core.Diagram, error) {
		out := *d
		out.Language = l
		return &out, nil
	},
	WriteJSON: func(raw []byte) ([]byte, error) { return raw, nil },
}
