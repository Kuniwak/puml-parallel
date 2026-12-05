// Package gomarkers is the markers of the Go glue, version 2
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
//	| exists | csdfbuiltin.Exists("TYPE", ?bound, FORM) |
//	| apply | csdfbuiltin.Apply("FUNCTION", csdfbuiltin.Names(_in, ...), csdfbuiltin.Names(_out, ...), csdfbuiltin.Names(_unchanged, ...), csdfbuiltin.Pairs(csdfbuiltin.Names(_to, _from), ...)) |
//	| inputs | csdfbuiltin.Inputs("FUNCTION", csdfbuiltin.Names(_in, ...), csdfbuiltin.Names(_field, ...)) |
//	| promote_inputs, promote, create | csdfbuiltin.PromoteInputs(FORM, T map, T key), .Promote, .Create |
//	| remove | csdfbuiltin.Remove(T map, T key) |
//	| join | csdfbuiltin.Join(FORM, FORM) |
//	| hide | csdfbuiltin.Hide(FORM, _field) |
//	| index (a TERM) | csdfbuiltin.Index(T map, T key) |
//	| field (a TERM) | csdfbuiltin.Field(T, "NAME") |
//	| let | csdfbuiltin.Let(FORM, _hole, T, ...) |
//
// The bound name of an exists is a bound hole ?name, which the tools cut
// and the glue reads as any hole; version 1, which only csdflint -rewrite
// lifts, spells it as a hole $name, and spells the rest alike.
//
// A conjunction of markers and other atoms is joined by &&. A TERM T is a
// hole, an index or a field, a literal (csdfbuiltin.Int(n), .Float(f), .Str("s"), .Bool(b), and
// .Tup(...) or .Dict(k, v, ...) of literals, the keys of a Dict strings) or any other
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
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// Language is the language of the Go glue; Markers the version of the
// spellings Render writes, and Reads those Lift reads.
const (
	Language = "go"
	Markers  = "2"
)

// Reads are the versions of the spellings Lift reads.
var Reads = []string{"1", "2"}

// Package is the name of the marker package, the one name a marker calls
// through.
const Package = "csdfbuiltin"

// Shape is the shape of an argument of a construct: a TERM; a STRING, a
// name written as a string; a HOLE, an argument; HOLES, csdfbuiltin.Names
// of them; PAIRS, csdfbuiltin.Pairs of csdfbuiltin.Names of two; a FORM;
// BINDINGS, the last shape of a construct, a HOLE and a TERM for each
// binding, as arguments of the construct's own.
type Shape string

const (
	ShapeTerm     Shape = "term"
	ShapeString   Shape = "string"
	ShapeHole     Shape = "hole"
	ShapeHoles    Shape = "holes"
	ShapePairs    Shape = "pairs"
	ShapeForm     Shape = "form"
	ShapeBindings Shape = "bindings"
)

// Construct is a construct as the markers spell it: its name in a FORM, the
// function of the marker package spelling it, the shapes of its arguments
// in order, and, when it takes more, the shape of the rest (Rest, "" for
// none) and how many of them at least. Its FORM holds the arguments as a
// list, or, given Fields, as an object of those keys in order. Evaluable
// says whether a glue can evaluate it; the tools evaluate every one. Term
// says it is a TERM, spelled where a TERM stands, not a FORM.
type Construct struct {
	Term      bool
	Name      string
	Spelling  string
	Shapes    []Shape
	Rest      Shape
	Least     int
	Fields    []string
	Evaluable bool
}

// Constructs are the constructs of the table every glue's markers read
// (csdfbmc/constructs), in its order, spelled as the Go glue spells them.
var Constructs = constructsOf(constructs.Rows())

func constructsOf(rows []constructs.Row) []Construct {
	out := make([]Construct, len(rows))
	for i, r := range rows {
		spelling, ok := r.Spellings[Language]
		if !ok {
			panic(fmt.Sprintf("gomarkers: the table of the constructs spells %s in no Go", r.Name))
		}
		shapes := make([]Shape, len(r.Shapes))
		for j, sh := range r.Shapes {
			shapes[j] = Shape(sh)
		}
		out[i] = Construct{Term: r.Term, Name: r.Name, Spelling: spelling, Shapes: shapes, Rest: Shape(r.Rest), Least: r.Least, Fields: r.Fields, Evaluable: r.Evaluable}
	}
	return out
}

// namesSpelling and pairsSpelling are the functions of the marker package
// spelling HOLES and PAIRS; neither is a construct.
const (
	namesSpelling = "Names"
	pairsSpelling = "Pairs"
)

// ConstructByName is the construct of the name name in a FORM; ok is false
// for a name of no construct.
func ConstructByName(name string) (Construct, bool) {
	i := slices.IndexFunc(Constructs, func(c Construct) bool { return c.Name == name })
	if i < 0 {
		return Construct{}, false
	}
	return Constructs[i], true
}

// ConstructBySpelling is the construct the marker package's function
// spelling spells; ok is false for a function of no construct.
func ConstructBySpelling(spelling string) (Construct, bool) {
	i := slices.IndexFunc(Constructs, func(c Construct) bool { return c.Spelling == spelling })
	if i < 0 {
		return Construct{}, false
	}
	return Constructs[i], true
}

// shapes are the shapes of n arguments of c, the BINDINGS a HOLE and a
// TERM for each binding; ok is false when c takes no n arguments.
func (c Construct) shapes(n int) ([]Shape, bool) {
	if fixed, ok := c.bindingsAt(); ok {
		if n-fixed < 2 || (n-fixed)%2 != 0 {
			return nil, false
		}
		out := slices.Clone(c.Shapes[:fixed])
		for len(out) < n {
			out = append(out, ShapeHole, ShapeTerm)
		}
		return out, true
	}
	if c.Rest == "" && n == len(c.Shapes) || c.Rest != "" && n >= len(c.Shapes)+c.Least {
		out := slices.Clone(c.Shapes)
		for len(out) < n {
			out = append(out, c.Rest)
		}
		return out, true
	}
	return nil, false
}

// bindingsAt is the index of the BINDINGS of c, its last shape; ok is
// false for a construct of none.
func (c Construct) bindingsAt() (int, bool) {
	n := len(c.Shapes)
	if n == 0 || c.Shapes[n-1] != ShapeBindings {
		return 0, false
	}
	return n - 1, true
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
