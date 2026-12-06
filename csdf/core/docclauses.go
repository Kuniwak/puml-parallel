package core

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"
)

// ReadDiagramDoc is the document raw, the JSON MarshalDiagram writes,
// refusing a key DiagramDoc has no field for and another version. Unlike
// UnmarshalDiagram, it does not check that the diagram is well formed, so
// it reads a diagram whose clauses a glue's markers bind names in
// (docs/NO_BUILTIN_SYNTAX.md, Binders) before they are lifted.
func ReadDiagramDoc(raw []byte) (DiagramDoc, error) {
	var doc DiagramDoc
	if err := jsonstrict.Decode(raw, &doc); err != nil {
		return DiagramDoc{}, fmt.Errorf("core.ReadDiagramDoc: %w", err)
	}
	if doc.Version != DiagramJSONVersion {
		return DiagramDoc{}, fmt.Errorf("core.ReadDiagramDoc: version %d, but this reads version %d", doc.Version, DiagramJSONVersion)
	}
	return doc, nil
}

// Clauses are the clauses of doc in order: the start edge's post, each
// edge's guard and post, each end edge's guard. Unlike Diagram, it does
// not check the names the clauses read, so a clause may read a name a
// glue's marker binds (docs/NO_BUILTIN_SYNTAX.md, Binders).
func (doc DiagramDoc) Clauses() ([]clause.And, error) {
	var out []clause.And
	_, err := RewriteClauses(&doc, func(f clause.And, _ Role) (clause.And, bool, error) {
		out = append(out, f)
		return f, false, nil
	})
	if err != nil {
		return nil, fmt.Errorf("core.DiagramDoc.Clauses: %w", err)
	}
	return out, nil
}

// Role is where a clause stands: a guard or a post.
type Role string

// The roles of a clause, as the evaluator protocol names them.
const (
	RoleGuard Role = "guard"
	RolePost  Role = "post"
)

// RewriteClauses replaces each clause of doc, in the order of Clauses, by
// what rewrite makes of it and its role, writing back only the clauses
// rewrite says it changed; changed says whether any is. An error names the
// clause.
func RewriteClauses(doc *DiagramDoc, rewrite func(clause.And, Role) (clause.And, bool, error)) (changed bool, err error) {
	one := func(docs *[]FormulaDoc, role Role, where string) error {
		f, err := FormulaOfDocs(*docs)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		g, ch, err := rewrite(f, role)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		if !ch {
			return nil
		}
		out, err := FormulaDocOf(g)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		*docs, changed = out, true
		return nil
	}
	if err := one(&doc.InitPost, RolePost, "the start edge"); err != nil {
		return false, err
	}
	for i := range doc.Edges {
		e := &doc.Edges[i]
		where := fmt.Sprintf("%s --> %s : %s (line %d)", e.Src, e.Dst, e.Label, e.Line)
		if err := one(&e.Guard, RoleGuard, where); err != nil {
			return false, err
		}
		if err := one(&e.Post, RolePost, where); err != nil {
			return false, err
		}
	}
	for i := range doc.Ends {
		if err := one(&doc.Ends[i].Guard, RoleGuard, "the end edge from "+doc.Ends[i].Src); err != nil {
			return false, err
		}
	}
	return changed, nil
}

// Lift reads a clause f of role, in a diagram recording the language
// recorded (nil for none), with the constructs its markers spell read as the
// builtins of the same constructs (docs/NO_BUILTIN_SYNTAX.md).
type Lift func(f clause.And, role Role, recorded *Language) (clause.And, error)

// Spell writes f, a clause of role lifted from a diagram recording the
// language recorded (nil for none), as that diagram spells it, one
// conjunct for each conjunct of f, those of a nested and in their place
// (clause.Flat): an atom as it is, a construct and a let rendered back by
// the glue of recorded (docs/NO_BUILTIN_SYNTAX.md, Display).
type Spell func(f clause.And, role Role, recorded *Language) (clause.And, error)

// AsWritten writes f back as a diagram recording no language spells it
// (Spell): each conjunct as it is.
func AsWritten(f clause.And, _ Role, _ *Language) (clause.And, error) {
	return clause.And{Conjuncts: clause.Flat(f)}, nil
}

// SpellDiagram is d with every clause, the start edge's post, each edge's
// guard and post and each end edge's guard, as spell writes it back in the
// language d records; d is left as it is. An error names the line of the
// clause spell cannot write.
func SpellDiagram(d *Diagram, spell Spell) (*Diagram, error) {
	out := *d
	at := func(f clause.And, role Role, line int) (clause.And, error) {
		spelled, err := spell(f, role, d.Language)
		if err != nil {
			return clause.And{}, fmt.Errorf("line %d: %w", line, err)
		}
		return spelled, nil
	}
	var err error
	if out.InitPost, err = at(d.InitPost, RolePost, d.InitLine); err != nil {
		return nil, err
	}
	out.Edges = make([]Edge, len(d.Edges))
	for i, e := range d.Edges {
		if e.Guard, err = at(e.Guard, RoleGuard, e.Line); err != nil {
			return nil, err
		}
		if e.Post, err = at(e.Post, RolePost, e.Line); err != nil {
			return nil, err
		}
		out.Edges[i] = e
	}
	out.Ends = make([]End, len(d.Ends))
	for i, e := range d.Ends {
		if e.Guard, err = spell(e.Guard, RoleGuard, d.Language); err != nil {
			return nil, err
		}
		out.Ends[i] = e
	}
	return &out, nil
}
