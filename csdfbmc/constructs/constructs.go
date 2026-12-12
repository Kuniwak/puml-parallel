// Package constructs holds the table of the constructs
// (docs/NO_BUILTIN_SYNTAX.md, Constructs) that every glue's markers read:
// each construct's name, the shapes of its arguments, the shape of the
// rest and how many at least, the keys of its FORM's object, whether a
// glue can evaluate it, its spelling in each glue, and its template phrase
// in each natural language (csdfbmc.nl_glue). The Python glue
// (csdfbmc.python_markers) reads constructs.json beside its package; the
// Go glue (csdf/glue/golang/markers) reads JSON.
package constructs

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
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
	// Optional is how many of the last Shapes a marker may leave out, and
	// OmittedTemplates its phrase by natural language when it does.
	Optional         int               `json:"optional"`
	OmittedTemplates map[string]string `json:"omitted_templates"`
}

// HasRest says whether r takes, after its shapes, a rest of arguments of
// one shape.
func (r Row) HasRest() bool { return r.Rest != "" }

// Takes says whether r takes n arguments: its shapes, but for at most
// Optional of the last, then, where it has a rest, at least Least more.
func (r Row) Takes(n int) bool {
	if !r.HasRest() {
		return r.Required() <= n && n <= len(r.Shapes)
	}
	return n >= len(r.Shapes)+r.Least
}

// Required is how many of r's shapes a marker may not leave out.
func (r Row) Required() int { return len(r.Shapes) - r.Optional }

// IsOptional says whether a marker may leave out r's k-th shape.
func (r Row) IsOptional(k int) bool { return k >= r.Required() && k < len(r.Shapes) }

// Check refuses a row that may leave out shapes but has no phrase for that
// in a language it has a template in.
func (r Row) Check() error {
	if r.Optional == 0 {
		return nil
	}
	for lang := range r.Templates {
		if _, ok := r.OmittedTemplates[lang]; !ok {
			return fmt.Errorf("the construct %s may leave out arguments but has no omitted template in %s", r.Name, lang)
		}
	}
	return nil
}

// Arguments are the arguments of r a FORM object gives, get reading the
// value of a field: the value of each of its Fields in order. An optional
// field left out ends them; a field left out before one given, or one r
// may not leave out, is refused.
func (r Row) Arguments(get func(field string) (any, bool)) ([]any, error) {
	var args []any
	for i, f := range r.Fields {
		a, ok := get(f)
		if !ok {
			if slices.ContainsFunc(r.Fields[i:], func(g string) bool { _, given := get(g); return given }) || i < r.Required() {
				return nil, fmt.Errorf("the construct %s is given no '%s', a field it may not leave out", r.Name, f)
			}
			return args, nil
		}
		args = append(args, a)
	}
	return args, nil
}

// Rows are the constructs of the table, in its order.
var Rows = sync.OnceValue(func() []Row {
	var rows []Row
	if err := json.Unmarshal(JSON, &rows); err != nil {
		panic(fmt.Sprintf("constructs: constructs.json: %v", err))
	}
	for _, r := range rows {
		if err := r.Check(); err != nil {
			panic(fmt.Sprintf("constructs: constructs.json: %v", err))
		}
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
