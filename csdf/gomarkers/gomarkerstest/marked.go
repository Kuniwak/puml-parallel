// Package gomarkerstest gives tests diagrams spelled by the Go glue's
// markers.
package gomarkerstest

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Marked is the diagram JSON data, its clauses lifted, with each
// conjunct of its clauses written by rendering.WriteClause as the Go
// glue's marker, keeping the list of conjuncts, recording the Go glue's
// language.
func Marked(t testing.TB, data []byte) []byte {
	t.Helper()
	doc, err := core.ReadDiagramDoc(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.RewriteClauses(&doc, func(f clause.And, role core.Role) (clause.And, bool, error) {
		out := clause.And{}
		for _, c := range f.Conjuncts {
			written, err := rendering.WriteClause(gomarkers.Glue{}, clause.And{Conjuncts: []clause.Formula{c}}, role)
			if err != nil {
				return clause.And{}, false, err
			}
			out.Conjuncts = append(out.Conjuncts, written.Conjuncts...)
		}
		return out, true, nil
	}); err != nil {
		t.Fatal(err)
	}
	l := gomarkers.Glue{}.Language()
	doc.Language = &l
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
