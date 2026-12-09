// Package diagramtest compares diagrams, as csdfpromote -format json prints
// them, by what they mean.
package diagramtest

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

// Semantic is the diagram JSON source reads without what does not change its
// meaning: the language it records, its name, which holds the command line
// that wrote it, and its line numbers, which a directive shifts.
func Semantic(t testing.TB, source io.Reader) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.NewDecoder(source).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	delete(doc, "language")
	delete(doc, "name")
	withoutLines(doc)
	return doc
}

func withoutLines(x any) {
	switch x := x.(type) {
	case map[string]any:
		for k, v := range x {
			if k == "line" || strings.HasSuffix(k, "_line") {
				delete(x, k)
				continue
			}
			withoutLines(v)
		}
	case []any:
		for _, v := range x {
			withoutLines(v)
		}
	}
}
