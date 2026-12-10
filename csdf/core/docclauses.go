package core

import (
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"
)

// ReadDiagramDoc is the document raw, the JSON MarshalDiagram writes,
// refusing a key DiagramDoc has no field for and another version. Unlike
// ReadDiagram, it does not check that the diagram is well formed, so
// it reads a diagram whose clauses a glue's markers bind names in
// (docs/NO_BUILTIN_SYNTAX.md, Binders) before they are lifted.
func ReadDiagramDoc(source io.Reader) (DiagramDoc, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return DiagramDoc{}, fmt.Errorf("core.ReadDiagramDoc: %w", err)
	}
	var doc DiagramDoc
	if err := jsonstrict.Decode(raw, &doc); err != nil {
		return DiagramDoc{}, fmt.Errorf("core.ReadDiagramDoc: %w", err)
	}
	if doc.Version != DiagramJSONVersion {
		return DiagramDoc{}, fmt.Errorf("core.ReadDiagramDoc: version %d, but this reads version %d", doc.Version, DiagramJSONVersion)
	}
	return doc, nil
}

// Clauses are the clauses of doc in order: the start edge's post, then each
// edge's guard and post. Unlike Diagram, it does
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
		where := fmt.Sprintf("%s --> %s : %s (%s)", e.Src, e.Dst, e.Label, Where(PositionsOf(e.Drawn)))
		if err := one(&e.Guard, RoleGuard, where); err != nil {
			return false, err
		}
		if err := one(&e.Post, RolePost, where); err != nil {
			return false, err
		}
	}
	return changed, nil
}

// Lift reads a clause f of role, in a diagram recording the language
// recorded (nil for none), with the constructs its markers spell read as the
// builtins of the same constructs (docs/NO_BUILTIN_SYNTAX.md).
type Lift func(f clause.And, role Role, recorded *Language) (Lifted, error)

// Lifted is a clause as a reader reads it: Clause, the formulas the tools
// read, and Conjuncts, its top-level conjuncts as a display shows them
// (docs/NO_BUILTIN_SYNTAX.md, Display).
type Lifted struct {
	Clause    clause.And
	Conjuncts []Conjunct
}

// Conjunct is a top-level conjunct of a lifted clause: Read, the formulas
// the tools read of it, and Shown, the conjunct as its glue writes it, an
// atom the glue keeps opaque as it is.
type Conjunct struct {
	Read  clause.And
	Shown clause.And
}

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

// LiftReading is the Lift reading a clause by read, which writes no
// conjunct otherwise than as it reads it (LiftedAsWritten).
func LiftReading(read func(f clause.And, role Role, recorded *Language) (clause.And, error)) Lift {
	return func(f clause.And, role Role, recorded *Language) (Lifted, error) {
		c, err := read(f, role, recorded)
		if err != nil {
			return Lifted{}, err
		}
		return LiftedAsWritten(c), nil
	}
}

// LiftedAsWritten is f read as written: each of its top-level conjuncts,
// those of a nested and in their place (clause.Flat), shown as it is read.
func LiftedAsWritten(f clause.And) Lifted {
	out := Lifted{Clause: f}
	for _, c := range clause.Flat(f) {
		one := clause.And{Conjuncts: []clause.Formula{c}}
		out.Conjuncts = append(out.Conjuncts, Conjunct{Read: one, Shown: one})
	}
	return out
}
