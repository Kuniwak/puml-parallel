package core

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
)

// ReadDiagramDoc is the document raw, the JSON MarshalDiagram writes,
// refusing a key DiagramDoc has no field for and another version. Unlike
// UnmarshalDiagram, it does not check that the diagram is well formed, so
// it reads a diagram whose clauses a glue's markers bind names in
// (docs/NO_BUILTIN_SYNTAX.md, Binders) before they are lifted.
func ReadDiagramDoc(raw []byte) (DiagramDoc, error) {
	var doc DiagramDoc
	if err := strict(raw, &doc); err != nil {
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
	_, err := RewriteClauses(&doc, func(f clause.And) (clause.And, bool, error) {
		out = append(out, f)
		return f, false, nil
	})
	if err != nil {
		return nil, fmt.Errorf("core.DiagramDoc.Clauses: %w", err)
	}
	return out, nil
}

// RewriteClauses replaces each clause of doc, in the order of Clauses, by
// what rewrite makes of it, writing back only the clauses rewrite says it
// changed; changed says whether any is. An error names the clause.
func RewriteClauses(doc *DiagramDoc, rewrite func(clause.And) (clause.And, bool, error)) (changed bool, err error) {
	one := func(docs *[]FormulaDoc, where string) error {
		f, err := FormulaOfDocs(*docs)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		g, ch, err := rewrite(f)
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
	if err := one(&doc.InitPost, "the start edge"); err != nil {
		return false, err
	}
	for i := range doc.Edges {
		e := &doc.Edges[i]
		where := fmt.Sprintf("%s --> %s : %s (line %d)", e.Src, e.Dst, e.Label, e.Line)
		if err := one(&e.Guard, where); err != nil {
			return false, err
		}
		if err := one(&e.Post, where); err != nil {
			return false, err
		}
	}
	for i := range doc.Ends {
		if err := one(&doc.Ends[i].Guard, "the end edge from "+doc.Ends[i].Src); err != nil {
			return false, err
		}
	}
	return changed, nil
}
