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

// WithoutGlue reads a clause of a diagram composed without a glue: as it is
// written, refusing, as an *Error, a diagram that records a language, whose
// markers only a glue of that language reads.
func WithoutGlue(f clause.And, _ core.Role, recorded *core.Language) (clause.And, error) {
	if err := NoLanguage(recorded); err != nil {
		return clause.And{}, err
	}
	return f, nil
}

// NoLanguage refuses, as an *Error, a language l a diagram composed without
// a glue records.
func NoLanguage(l *core.Language) error {
	if l != nil {
		return &Error{fmt.Errorf("the diagram records the language %s %s; compose it with a glue of that language", l.Name, l.Version)}
	}
	return nil
}

// Languages refuses, as an *Error, a diagram of ds recording a language
// other than g's.
func Languages(ds []*core.Diagram, g Glue) error {
	for _, d := range ds {
		if err := Recorded(d.Language, g); err != nil {
			return &Error{err}
		}
	}
	return nil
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
// Check refuses operands it cannot compose, and Write is the diagram to
// print.
type Composing struct {
	Lift  func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error)
	Check func(ds []*core.Diagram) error
	Write func(d *core.Diagram) (*core.Diagram, error)
}

// ComposingWith composes through g: it lifts the operands' markers, refuses
// an operand recording another language, and writes every construct as a
// marker of g, recording g's language.
func ComposingWith(g Glue) Composing {
	return Composing{
		Lift:  LiftWith(g),
		Check: func(ds []*core.Diagram) error { return Languages(ds, g) },
		Write: func(d *core.Diagram) (*core.Diagram, error) { return Mark(d, g) },
	}
}

// ComposingWithoutGlue composes as the tools did before glues spelled
// constructs: it reads the operands as written, refuses one recording a
// language, and writes the builtins in the tools' own syntax.
var ComposingWithoutGlue = Composing{
	Lift: WithoutGlue,
	Check: func(ds []*core.Diagram) error {
		for _, d := range ds {
			if err := NoLanguage(d.Language); err != nil {
				return err
			}
		}
		return nil
	},
	Write: func(d *core.Diagram) (*core.Diagram, error) { return d, nil },
}
