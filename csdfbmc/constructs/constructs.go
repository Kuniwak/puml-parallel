// Package constructs holds the table of the constructs
// (docs/NO_BUILTIN_SYNTAX.md, Constructs) that every glue's markers read:
// each construct's name, the shapes of its arguments, the shape of the
// rest and how many at least, the keys of its FORM's object, whether a
// glue can evaluate it, its spelling in each glue, and its template phrase
// in each natural language (csdfbmc.nl_glue). The Python glue
// (csdfbmc.python_markers) reads constructs.json beside its package; the
// Go glue (csdf/bmc/gomarkers) reads JSON.
package constructs

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// JSON is constructs.json.
//
//go:embed constructs.json
var JSON []byte

// Row is a construct of the table as JSON writes it.
type Row struct {
	Name      string            `json:"name"`
	Term      bool              `json:"term"`
	Shapes    []string          `json:"shapes"`
	Rest      string            `json:"rest"`
	Least     int               `json:"least"`
	Fields    []string          `json:"fields"`
	Evaluable bool              `json:"evaluable"`
	Spellings map[string]string `json:"spellings"`
	Templates map[string]string `json:"templates"`
}

// Rows are the constructs of the table, in its order.
var Rows = sync.OnceValue(func() []Row {
	var rows []Row
	if err := json.Unmarshal(JSON, &rows); err != nil {
		panic(fmt.Sprintf("constructs: constructs.json: %v", err))
	}
	return rows
})

// Fields are the keys of the FORM object of the construct name, in order;
// ok is false for a construct of no fields or of no such name.
func Fields(name string) (fields []string, ok bool) {
	for _, r := range Rows() {
		if r.Name == name {
			return r.Fields, r.Fields != nil
		}
	}
	return nil, false
}
