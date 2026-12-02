// Package gomarkers is the markers of the Go glue, version 1
// (docs/NO_BUILTIN_SYNTAX.md): each construct is spelled as a call of the
// marker package, csdfbuiltin.Name(...), its arguments in the order of the
// construct. Render and Lift are a static table, a function of the
// construct and its arguments only: they need no compiled model, so a
// composing tool can ask them, and the checker lifts with the same table.
//
//	| Construct | Spelling |
//	|---|---|
//	| eq, ne, in, notin | csdfbuiltin.Eq(T, T), .Ne, .In, .Notin |
//	| at | csdfbuiltin.At(T, "STATE", ...) |
//	| update | csdfbuiltin.Update(T after, T before, T key, T value) |
//	| frame | csdfbuiltin.Frame(T after, T before, T key, ...) |
//	| empty | csdfbuiltin.Empty(T) |
//	| exists | csdfbuiltin.Exists("TYPE", _bound, FORM) |
//	| apply | csdfbuiltin.Apply("FUNCTION", csdfbuiltin.Names(_in, ...), csdfbuiltin.Names(_out, ...), csdfbuiltin.Names(_unchanged, ...), csdfbuiltin.Pairs(csdfbuiltin.Names(_to, _from), ...)) |
//	| inputs | csdfbuiltin.Inputs("FUNCTION", csdfbuiltin.Names(_in, ...), csdfbuiltin.Names(_field, ...)) |
//	| promote_inputs, promote, create | csdfbuiltin.PromoteInputs(FORM, T map, T key), .Promote, .Create |
//	| remove | csdfbuiltin.Remove(T map, T key) |
//	| join | csdfbuiltin.Join(FORM, FORM) |
//	| hide | csdfbuiltin.Hide(FORM, _field) |
//
// A conjunction of markers and other atoms is joined by &&. A TERM T is a
// hole, a literal (Int(n), Float(f), Str("s"), Bool(b), Tup(...) or
// Dict(k, v, ...) of literals, the keys of a Dict strings) or any other
// expression; a FORM is a marker, a conjunction, or any other expression,
// an atom. A name is a Go string literal.
//
// The sources here are Go expressions with each hole the name _N, N the
// index of the argument it reads, as the Go glue reads an atom
// (docs/GO_GLUE.md, Atoms).
package gomarkers

import (
	"bytes"
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Language is the language of the Go glue; Markers the version of the
// spellings Render writes, and Reads those Lift reads.
const (
	Language = "go"
	Markers  = "1"
)

// Reads are the versions of the spellings Lift reads.
var Reads = []string{"1"}

// Package is the name of the marker package, the one name a marker calls
// through.
const Package = "csdfbuiltin"

// Shape is the shape of an argument of a construct: a TERM; a STRING, a
// name written as a string; a HOLE, an argument; HOLES, csdfbuiltin.Names
// of them; PAIRS, csdfbuiltin.Pairs of csdfbuiltin.Names of two; a FORM.
type Shape string

const (
	ShapeTerm   Shape = "term"
	ShapeString Shape = "string"
	ShapeHole   Shape = "hole"
	ShapeHoles  Shape = "holes"
	ShapePairs  Shape = "pairs"
	ShapeForm   Shape = "form"
)

// Construct is a construct as the markers spell it: its name in a FORM, the
// function of the marker package spelling it, the shapes of its arguments
// in order, and, when it takes more, the shape of the rest (Rest, "" for
// none) and how many of them at least. Its FORM holds the arguments as a
// list, or, given Fields, as an object of those keys in order.
type Construct struct {
	Name     string
	Spelling string
	Shapes   []Shape
	Rest     Shape
	Least    int
	Fields   []string
}

var mapFields = []string{"body", "map", "key"}

// Constructs are the constructs, in the order of the table of
// docs/NO_BUILTIN_SYNTAX.md.
var Constructs = []Construct{
	{Name: "eq", Spelling: "Eq", Shapes: []Shape{ShapeTerm, ShapeTerm}},
	{Name: "ne", Spelling: "Ne", Shapes: []Shape{ShapeTerm, ShapeTerm}},
	{Name: "in", Spelling: "In", Shapes: []Shape{ShapeTerm, ShapeTerm}},
	{Name: "notin", Spelling: "Notin", Shapes: []Shape{ShapeTerm, ShapeTerm}},
	{Name: "at", Spelling: "At", Shapes: []Shape{ShapeTerm}, Rest: ShapeString, Least: 1},
	{Name: "update", Spelling: "Update", Shapes: []Shape{ShapeTerm, ShapeTerm, ShapeTerm, ShapeTerm}},
	{Name: "frame", Spelling: "Frame", Shapes: []Shape{ShapeTerm, ShapeTerm}, Rest: ShapeTerm},
	{Name: "empty", Spelling: "Empty", Shapes: []Shape{ShapeTerm}},
	{Name: "exists", Spelling: "Exists", Shapes: []Shape{ShapeString, ShapeHole, ShapeForm}, Fields: []string{"type", "bound", "body"}},
	{Name: "apply", Spelling: "Apply", Shapes: []Shape{ShapeString, ShapeHoles, ShapeHoles, ShapeHoles, ShapePairs},
		Fields: []string{"function", "in", "out", "unchanged", "copies"}},
	{Name: "inputs", Spelling: "Inputs", Shapes: []Shape{ShapeString, ShapeHoles, ShapeHoles}, Fields: []string{"function", "in", "fields"}},
	{Name: "promote_inputs", Spelling: "PromoteInputs", Shapes: []Shape{ShapeForm, ShapeTerm, ShapeTerm}, Fields: mapFields},
	{Name: "promote", Spelling: "Promote", Shapes: []Shape{ShapeForm, ShapeTerm, ShapeTerm}, Fields: mapFields},
	{Name: "create", Spelling: "Create", Shapes: []Shape{ShapeForm, ShapeTerm, ShapeTerm}, Fields: mapFields},
	{Name: "remove", Spelling: "Remove", Shapes: []Shape{ShapeTerm, ShapeTerm}, Fields: []string{"map", "key"}},
	{Name: "join", Spelling: "Join", Shapes: []Shape{ShapeForm, ShapeForm}},
	{Name: "hide", Spelling: "Hide", Shapes: []Shape{ShapeForm, ShapeHole}, Fields: []string{"body", "field"}},
}

// namesSpelling and pairsSpelling are the functions of the marker package
// spelling HOLES and PAIRS; neither is a construct.
const (
	namesSpelling = "Names"
	pairsSpelling = "Pairs"
)

func byName(name string) (Construct, bool) {
	i := slices.IndexFunc(Constructs, func(c Construct) bool { return c.Name == name })
	if i < 0 {
		return Construct{}, false
	}
	return Constructs[i], true
}

func bySpelling(spelling string) (Construct, bool) {
	i := slices.IndexFunc(Constructs, func(c Construct) bool { return c.Spelling == spelling })
	if i < 0 {
		return Construct{}, false
	}
	return Constructs[i], true
}

// shapes are the shapes of n arguments of c; ok is false when c takes no
// n arguments.
func (c Construct) shapes(n int) ([]Shape, bool) {
	if n == len(c.Shapes) || c.Rest != "" && n >= len(c.Shapes)+c.Least {
		out := slices.Clone(c.Shapes)
		for len(out) < n {
			out = append(out, c.Rest)
		}
		return out, true
	}
	return nil, false
}

// Form is a FORM of the protocol (docs/NO_BUILTIN_SYNTAX.md, Requests), as
// encoding/json decodes it with UseNumber: an object of one key. Lift
// gives the indices of arguments as int, a literal's numbers as
// json.Number, an atom as {"text": []string, "holes": []int, "primed":
// []bool}; Render reads those and what encoding/json decodes too.
type Form = map[string]any

// Equal says whether the forms a and b are one: equal as JSON.
func Equal(a, b any) bool {
	na, err := normal(a)
	if err != nil {
		return false
	}
	nb, err := normal(b)
	if err != nil {
		return false
	}
	return reflect.DeepEqual(na, nb)
}

func normal(x any) (any, error) {
	data, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var out any
	if err := d.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// holeName is the name _N of a hole.
var holeName = regexp.MustCompile(`\b_([0-9]+)\b`)

// Source is the Go expression of the atom of text and holes, each hole the
// name _N of the argument N it reads.
func Source(text []string, holes []int) string {
	var b strings.Builder
	b.WriteString(text[0])
	for i, h := range holes {
		b.WriteString("_" + strconv.Itoa(h))
		b.WriteString(text[i+1])
	}
	return b.String()
}

// Split is the text of source without its holes, and the argument each
// reads: the inverse of Source.
func Split(source string) ([]string, []int) {
	text := []string{}
	holes := []int{}
	last := 0
	for _, m := range holeName.FindAllStringSubmatchIndex(source, -1) {
		n, err := strconv.Atoi(source[m[2]:m[3]])
		if err != nil {
			continue
		}
		text = append(text, source[last:m[0]])
		holes = append(holes, n)
		last = m[1]
	}
	return append(text, source[last:]), holes
}
