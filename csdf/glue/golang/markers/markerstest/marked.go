// Package markerstest gives tests diagrams spelled by the Go glue's
// markers.
package markerstest

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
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
			written, err := rendering.WriteClause(markers.Glue{}, clause.And{Conjuncts: []clause.Formula{c}}, role)
			if err != nil {
				return clause.And{}, false, err
			}
			out.Conjuncts = append(out.Conjuncts, written.Conjuncts...)
		}
		return out, true, nil
	}); err != nil {
		t.Fatal(err)
	}
	l := markers.Glue{}.Language()
	doc.Language = &l
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// ConjunctKinds are the kinds of the conjuncts at the top of the clauses
// of the diagram JSON data, read as a document, whose markers may bind
// names.
func ConjunctKinds(t testing.TB, data []byte) map[string]bool {
	t.Helper()
	doc, err := core.ReadDiagramDoc(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	clauses, err := doc.Clauses()
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, f := range clauses {
		for _, c := range f.Conjuncts {
			switch c.(type) {
			case clause.Atom:
				kinds["atom"] = true
			case clause.Builtin:
				kinds["builtin"] = true
			case clause.Exists:
				kinds["exists"] = true
			}
		}
	}
	return kinds
}

// Unrecorded is the diagram JSON data, lifted, recording no language: a
// corpus of the tools' constructs, builtins and ∃, for a test of the Go
// glue's reading of them, its atoms read as they are written.
func Unrecorded(t testing.TB, data []byte) []byte {
	t.Helper()
	doc, err := core.ReadDiagramDoc(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	doc.Language = nil
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// UnrecordedFile is Unrecorded of the diagram JSON at path.
func UnrecordedFile(t testing.TB, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return Unrecorded(t, data)
}
