// Package markers is the part of the glues' markers no language spells
// (docs/NO_BUILTIN_SYNTAX.md, Constructs): the constructs of the table
// every glue reads (csdfbmc/constructs) with the shapes of their
// arguments, and how a FORM holds a construct's arguments. A glue's
// markers spell and read the arguments in their own language on top of it
// (csdf/bmc/gomarkers, csdf/provermarkers).
//
// The errors here say what is wrong with no prefix, for a glue to say
// where.
package markers

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// Shape is the shape of an argument of a construct: a TERM; a STRING, a
// name written as a string; a HOLE, an argument; HOLES, a list of them;
// PAIRS, a list of pairs of them; a FORM; BINDINGS, the last shape of a
// construct, a HOLE and a TERM for each binding.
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

// Construct is a construct as the markers of a language spell it: its
// name in a FORM, the word of the language spelling it, the shapes of its
// arguments in order, and, when it takes more, the shape of the rest
// (Rest, "" for none) and how many of them at least. Its FORM holds the
// arguments as a list, or, given Fields, as an object of those keys in
// order. Evaluable says whether a glue can evaluate it; the tools evaluate
// every one. Term says it is a TERM, spelled where a TERM stands, not a
// FORM.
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

// Table is the constructs of the table, in its order, spelled as language
// spells them; a construct the table spells in no such language panics.
func Table(language string) []Construct {
	rows := constructs.Rows()
	out := make([]Construct, len(rows))
	for i, r := range rows {
		spelling, ok := r.Spellings[language]
		if !ok {
			panic(fmt.Sprintf("markers: the table of the constructs spells %s in no %s", r.Name, language))
		}
		shapes := make([]Shape, len(r.Shapes))
		for j, sh := range r.Shapes {
			shapes[j] = Shape(sh)
		}
		out[i] = Construct{Term: r.Term, Name: r.Name, Spelling: spelling, Shapes: shapes, Rest: Shape(r.Rest), Least: r.Least, Fields: r.Fields, Evaluable: r.Evaluable}
	}
	return out
}

// ByName is the construct of cs of the name name in a FORM; ok is false
// for a name of none.
func ByName(cs []Construct, name string) (Construct, bool) {
	i := slices.IndexFunc(cs, func(c Construct) bool { return c.Name == name })
	if i < 0 {
		return Construct{}, false
	}
	return cs[i], true
}

// BySpelling is the construct of cs the word spelling spells; ok is false
// for a word of none.
func BySpelling(cs []Construct, spelling string) (Construct, bool) {
	i := slices.IndexFunc(cs, func(c Construct) bool { return c.Spelling == spelling })
	if i < 0 {
		return Construct{}, false
	}
	return cs[i], true
}

// FlatShapes are the shapes of n arguments of c, its BINDINGS flattened
// into a HOLE and a TERM for each binding (FlatBindings); ok is false when
// c takes no n arguments.
func (c Construct) FlatShapes(n int) ([]Shape, bool) {
	if fixed, ok := c.BindingsAt(); ok {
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

// BindingsAt is the index of the BINDINGS of c, its last shape; ok is
// false for a construct of none.
func (c Construct) BindingsAt() (int, bool) {
	n := len(c.Shapes)
	if n == 0 || c.Shapes[n-1] != ShapeBindings {
		return 0, false
	}
	return n - 1, true
}

// Arguments are the arguments args of c in a FORM, in the order of its
// shapes: args itself, a list, or the values of c's fields in args, an
// object. The BINDINGS stay one argument.
func Arguments(c Construct, args any) ([]any, error) {
	if c.Fields == nil {
		return List(args)
	}
	obj, ok := args.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the construct %s takes an object of %s, not %v", c.Name, strings.Join(c.Fields, ", "), args)
	}
	var as []any
	for _, f := range c.Fields {
		a, ok := obj[f]
		if !ok {
			return nil, fmt.Errorf("the construct %s has no %s: %v", c.Name, f, args)
		}
		as = append(as, a)
	}
	return as, nil
}

// FlatBindings are as, its argument fixed the list of bindings, with each
// binding a HOLE and a TERM in its place.
func FlatBindings(as []any, fixed int) ([]any, error) {
	bs, err := List(as[fixed])
	if err != nil {
		return nil, err
	}
	out := slices.Clone(as[:fixed])
	for _, b := range bs {
		obj, ok := b.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("a binding is an object of hole, primed and term, not %v", b)
		}
		out = append(out, obj["hole"], obj["term"])
	}
	return out, nil
}

// Bindings are flat, from the index fixed a HOLE and a TERM for each
// binding, with those as the list of bindings in their place, each hole
// primed as primed says: the inverse of FlatBindings.
func Bindings(flat []any, fixed int, primed []bool) []any {
	bs := []any{}
	for i := fixed; i+1 < len(flat); i += 2 {
		h := flat[i].(int)
		bs = append(bs, map[string]any{"hole": h, "primed": h < len(primed) && primed[h], "term": flat[i+1]})
	}
	return append(slices.Clone(flat[:fixed]), bs)
}

// Form is the FORM of the construct c of the arguments args, in the order
// of its shapes, its BINDINGS one argument.
func Form(c Construct, args []any) map[string]any {
	if c.Fields == nil {
		return map[string]any{c.Name: args}
	}
	fields := map[string]any{}
	for i, f := range c.Fields {
		fields[f] = args[i]
	}
	return map[string]any{c.Name: fields}
}

// OnlyKey is the key of form, an object of one key, and its value.
func OnlyKey(form any) (string, any, error) {
	obj, ok := form.(map[string]any)
	if !ok || len(obj) != 1 {
		return "", nil, fmt.Errorf("a form or a term is an object of one key, not %v", form)
	}
	for k, v := range obj {
		return k, v, nil
	}
	panic("unreachable")
}

// List is x, a list of a form, as a []any.
func List(x any) ([]any, error) {
	v := reflect.ValueOf(x)
	if x == nil || v.Kind() != reflect.Slice {
		return nil, fmt.Errorf("the arguments of a construct are a list, not %v", x)
	}
	out := make([]any, v.Len())
	for i := range out {
		out[i] = v.Index(i).Interface()
	}
	return out, nil
}

// Index is the index of an argument i is, an int or a number as
// encoding/json decodes it.
func Index(i any) (int, error) {
	var n int
	switch i := i.(type) {
	case int:
		n = i
	case float64:
		if i != float64(int(i)) {
			return 0, fmt.Errorf("%v is not the index of an argument", i)
		}
		n = int(i)
	case json.Number:
		m, err := strconv.Atoi(string(i))
		if err != nil {
			return 0, fmt.Errorf("%v is not the index of an argument", i)
		}
		n = m
	default:
		return 0, fmt.Errorf("%v is not the index of an argument", i)
	}
	if n < 0 {
		return 0, fmt.Errorf("%d is not the index of an argument", n)
	}
	return n, nil
}
