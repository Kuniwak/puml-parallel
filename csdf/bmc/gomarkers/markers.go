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
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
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

// -- lift ---------------------------------------------------------------------

// Lift is the FORM source spells, its arguments primed as primed says: a
// marker, or a conjunction of markers and other atoms; ok is false for any
// other source, an opaque atom.
func Lift(source string, primed []bool) (form Form, ok bool) {
	e, err := parser.ParseExpr(source)
	if err != nil {
		return nil, false
	}
	e = unparen(e)
	if !isMarker(e) && !(isAnd(e) && holdsMarker(e)) {
		return nil, false
	}
	l := &lifter{source: source, primed: primed}
	defer func() {
		if r := recover(); r != nil {
			if _, no := r.(notAMarker); !no {
				panic(r)
			}
			form, ok = nil, false
		}
	}()
	return l.form(e), true
}

// notAMarker is a call of the marker package that is no marker: of no
// construct, or with arguments not of its construct's shape.
type notAMarker struct{}

func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

func packageCall(e ast.Expr) (*ast.CallExpr, string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, "", false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != Package {
		return nil, "", false
	}
	return call, sel.Sel.Name, true
}

func isMarker(e ast.Expr) bool {
	_, _, ok := packageCall(e)
	return ok
}

func isAnd(e ast.Expr) bool {
	b, ok := e.(*ast.BinaryExpr)
	return ok && b.Op == token.LAND
}

// operands are the operands of the conjunction e, those of an operand
// that is a conjunction itself unless it is in parentheses.
func operands(e ast.Expr) []ast.Expr {
	if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.LAND {
		return append(operands(b.X), operands(b.Y)...)
	}
	return []ast.Expr{e}
}

func holdsMarker(e ast.Expr) bool {
	for _, o := range operands(e) {
		o = unparen(o)
		if isMarker(o) || isAnd(o) && holdsMarker(o) {
			return true
		}
	}
	return false
}

type lifter struct {
	source string
	primed []bool
}

func (l *lifter) form(e ast.Expr) Form {
	e = unparen(e)
	if isMarker(e) {
		return l.construct(e)
	}
	if isAnd(e) {
		var fs []any
		for _, o := range operands(e) {
			fs = append(fs, l.form(o))
		}
		return Form{"and": fs}
	}
	return Form{"atom": l.atom(e)}
}

func (l *lifter) atom(e ast.Expr) map[string]any {
	text, holes := Split(l.source[e.Pos()-1 : e.End()-1])
	return map[string]any{"text": text, "holes": holes, "primed": slices.Clone(l.primed)}
}

func (l *lifter) term(e ast.Expr) map[string]any {
	if h, ok := hole(e); ok {
		return map[string]any{"arg": h}
	}
	if v, ok := literal(e); ok {
		return map[string]any{"value": v}
	}
	return map[string]any{"term": l.atom(unparen(e))}
}

func (l *lifter) construct(e ast.Expr) Form {
	call, spelling, _ := packageCall(e)
	c, ok := bySpelling(spelling)
	if !ok || call.Ellipsis.IsValid() {
		panic(notAMarker{})
	}
	shapes, ok := c.shapes(len(call.Args))
	if !ok {
		panic(notAMarker{})
	}
	args := make([]any, len(call.Args))
	for i, a := range call.Args {
		switch shapes[i] {
		case ShapeTerm:
			args[i] = l.term(a)
		case ShapeString:
			args[i] = stringOf(a)
		case ShapeHole:
			args[i] = aHole(a)
		case ShapeHoles:
			args[i] = holesOf(a)
		case ShapePairs:
			args[i] = pairsOf(a)
		case ShapeForm:
			args[i] = l.form(a)
		}
	}
	if c.Fields == nil {
		return Form{c.Name: args}
	}
	fields := map[string]any{}
	for i, f := range c.Fields {
		fields[f] = args[i]
	}
	return Form{c.Name: fields}
}

func hole(e ast.Expr) (int, bool) {
	id, ok := e.(*ast.Ident)
	if !ok {
		return 0, false
	}
	m := holeName.FindStringSubmatch(id.Name)
	if m == nil || m[0] != id.Name {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

func aHole(e ast.Expr) int {
	h, ok := hole(e)
	if !ok {
		panic(notAMarker{})
	}
	return h
}

// spelledBy are the arguments of e when it is a call of the marker
// package's function spelling, else a panic of notAMarker.
func spelledBy(e ast.Expr, spelling string) []ast.Expr {
	call, s, ok := packageCall(e)
	if !ok || s != spelling || call.Ellipsis.IsValid() {
		panic(notAMarker{})
	}
	return call.Args
}

func holesOf(e ast.Expr) []int {
	out := []int{}
	for _, a := range spelledBy(e, namesSpelling) {
		out = append(out, aHole(a))
	}
	return out
}

func pairsOf(e ast.Expr) [][]int {
	out := [][]int{}
	for _, a := range spelledBy(e, pairsSpelling) {
		p := holesOf(a)
		if len(p) != 2 {
			panic(notAMarker{})
		}
		out = append(out, p)
	}
	return out
}

func stringOf(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		panic(notAMarker{})
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		panic(notAMarker{})
	}
	return s
}

// literal is the value e is, as Render writes a literal, as encoding/json
// decodes it with UseNumber; ok is false for any other expression.
func literal(e ast.Expr) (any, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil, false
	}
	fn, ok := call.Fun.(*ast.Ident)
	if !ok {
		return nil, false
	}
	switch fn.Name {
	case "Int", "Float":
		if len(call.Args) != 1 {
			return nil, false
		}
		text, ok := number(call.Args[0])
		if !ok {
			return nil, false
		}
		if fn.Name == "Int" {
			if _, err := strconv.ParseInt(text, 10, 64); err != nil {
				return nil, false
			}
			return json.Number(text), true
		}
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, false
		}
		return json.Number(clause.CanonicalFloat(f)), true
	case "Str":
		if len(call.Args) != 1 {
			return nil, false
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return nil, false
		}
		s, err := strconv.Unquote(lit.Value)
		return s, err == nil
	case "Bool":
		if len(call.Args) != 1 {
			return nil, false
		}
		id, ok := call.Args[0].(*ast.Ident)
		if !ok || id.Name != "true" && id.Name != "false" {
			return nil, false
		}
		return id.Name == "true", true
	case "Tup":
		out := []any{}
		for _, a := range call.Args {
			v, ok := literal(a)
			if !ok {
				return nil, false
			}
			out = append(out, v)
		}
		return out, true
	case "Dict":
		if len(call.Args)%2 != 0 {
			return nil, false
		}
		out := map[string]any{}
		for i := 0; i < len(call.Args); i += 2 {
			k, ok := literal(call.Args[i])
			if !ok {
				return nil, false
			}
			ks, ok := k.(string)
			if !ok {
				return nil, false
			}
			if _, twice := out[ks]; twice {
				return nil, false
			}
			v, ok := literal(call.Args[i+1])
			if !ok {
				return nil, false
			}
			out[ks] = v
		}
		return out, true
	}
	return nil, false
}

// number is the text of the number e, signed; ok is false for anything
// else.
func number(e ast.Expr) (string, bool) {
	sign := ""
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		sign, e = "-", u.X
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT && lit.Kind != token.FLOAT {
		return "", false
	}
	if strings.ContainsAny(lit.Value, "_xXoObB") || len(lit.Value) > 1 && lit.Value[0] == '0' && !strings.ContainsAny(lit.Value, ".eE") {
		return "", false
	}
	return sign + lit.Value, true
}

// -- render -------------------------------------------------------------------

// Render is the source spelling form, each hole as the name _N.
func Render(form any) (string, error) {
	name, args, err := onlyKey(form)
	if err != nil {
		return "", err
	}
	switch name {
	case "and":
		fs, err := list(args)
		if err != nil {
			return "", err
		}
		parts := make([]string, len(fs))
		for i, f := range fs {
			if parts[i], err = operand(f); err != nil {
				return "", err
			}
		}
		return strings.Join(parts, " && "), nil
	case "atom":
		return atomSource(args)
	}
	c, ok := byName(name)
	if !ok {
		names := make([]string, len(Constructs))
		for i, c := range Constructs {
			names[i] = c.Name
		}
		return "", fmt.Errorf("gomarkers.Render: no construct %q; the constructs are %s", name, strings.Join(names, ", "))
	}
	var as []any
	if c.Fields == nil {
		if as, err = list(args); err != nil {
			return "", err
		}
	} else {
		obj, ok := args.(map[string]any)
		if !ok {
			return "", fmt.Errorf("gomarkers.Render: the construct %s takes an object of %s, not %v", name, strings.Join(c.Fields, ", "), args)
		}
		for _, f := range c.Fields {
			a, ok := obj[f]
			if !ok {
				return "", fmt.Errorf("gomarkers.Render: the construct %s has no %s: %v", name, f, args)
			}
			as = append(as, a)
		}
	}
	shapes, ok := c.shapes(len(as))
	if !ok {
		return "", fmt.Errorf("gomarkers.Render: the construct %s takes no %d arguments: %v", name, len(as), form)
	}
	written := make([]string, len(as))
	for i, a := range as {
		if written[i], err = renderArg(shapes[i], a); err != nil {
			return "", err
		}
	}
	return Package + "." + c.Spelling + "(" + strings.Join(written, ", ") + ")", nil
}

func renderArg(s Shape, a any) (string, error) {
	switch s {
	case ShapeTerm:
		return term(a)
	case ShapeString:
		str, ok := a.(string)
		if !ok {
			return "", fmt.Errorf("gomarkers.Render: %v is not a name, which a marker writes as a string", a)
		}
		return strconv.Quote(str), nil
	case ShapeHole:
		return holeOf(a)
	case ShapeHoles:
		return namesOf(a)
	case ShapePairs:
		ps, err := list(a)
		if err != nil {
			return "", err
		}
		written := make([]string, len(ps))
		for i, p := range ps {
			pair, err := list(p)
			if err != nil {
				return "", err
			}
			if len(pair) != 2 {
				return "", fmt.Errorf("gomarkers.Render: %v is not a pair", p)
			}
			if written[i], err = namesOf(p); err != nil {
				return "", err
			}
		}
		return Package + "." + pairsSpelling + "(" + strings.Join(written, ", ") + ")", nil
	case ShapeForm:
		return Render(a)
	}
	return "", fmt.Errorf("gomarkers.Render: no shape %q", s)
}

func namesOf(a any) (string, error) {
	hs, err := list(a)
	if err != nil {
		return "", err
	}
	written := make([]string, len(hs))
	for i, h := range hs {
		if written[i], err = holeOf(h); err != nil {
			return "", err
		}
	}
	return Package + "." + namesSpelling + "(" + strings.Join(written, ", ") + ")", nil
}

// operand is form as an operand of &&: in parentheses when it binds more
// loosely.
func operand(form any) (string, error) {
	source, err := Render(form)
	if err != nil {
		return "", err
	}
	name, _, _ := onlyKey(form)
	if name == "and" || name == "atom" && loose(source) {
		return "(" + source + ")", nil
	}
	return source, nil
}

// loose says whether source binds as loosely as && or more, or is no one
// expression.
func loose(source string) bool {
	e, err := parser.ParseExpr(source)
	if err != nil {
		return true
	}
	b, ok := e.(*ast.BinaryExpr)
	return ok && (b.Op == token.LAND || b.Op == token.LOR)
}

func term(t any) (string, error) {
	kind, v, err := onlyKey(t)
	if err != nil {
		return "", err
	}
	switch kind {
	case "arg":
		return holeOf(v)
	case "value":
		return literalSource(v)
	case "term":
		source, err := atomSource(v)
		if err != nil {
			return "", err
		}
		if _, err := parser.ParseExpr(source); err != nil {
			return "(" + source + ")", nil
		}
		return source, nil
	}
	return "", fmt.Errorf("gomarkers.Render: a term is an arg, a value or a term, not %v", t)
}

func literalSource(v any) (string, error) {
	switch v := v.(type) {
	case bool:
		return "Bool(" + strconv.FormatBool(v) + ")", nil
	case json.Number:
		if clause.IsFloatText(string(v)) {
			f, err := v.Float64()
			if err != nil {
				return "", fmt.Errorf("gomarkers.Render: %w", err)
			}
			return "Float(" + clause.CanonicalFloat(f) + ")", nil
		}
		if _, err := v.Int64(); err != nil {
			return "", fmt.Errorf("gomarkers.Render: %s has no literal in the markers: an integer is of 64 bits", v)
		}
		return "Int(" + string(v) + ")", nil
	case int:
		return "Int(" + strconv.Itoa(v) + ")", nil
	case int64:
		return "Int(" + strconv.FormatInt(v, 10) + ")", nil
	case float64:
		return "Float(" + clause.CanonicalFloat(v) + ")", nil
	case string:
		return "Str(" + strconv.Quote(v) + ")", nil
	case []any:
		written := make([]string, len(v))
		for i, e := range v {
			var err error
			if written[i], err = literalSource(e); err != nil {
				return "", err
			}
		}
		return "Tup(" + strings.Join(written, ", ") + ")", nil
	case map[string]any:
		keys := slices.Sorted(func(yield func(string) bool) {
			for k := range v {
				if !yield(k) {
					return
				}
			}
		})
		written := make([]string, 0, 2*len(v))
		for _, k := range keys {
			value, err := literalSource(v[k])
			if err != nil {
				return "", err
			}
			written = append(written, "Str("+strconv.Quote(k)+")", value)
		}
		return "Dict(" + strings.Join(written, ", ") + ")", nil
	}
	return "", fmt.Errorf("gomarkers.Render: %v has no literal in the markers: a literal is an integer, a float, a string, a truth value, or a tuple or a map of literals", v)
}

func holeOf(i any) (string, error) {
	n, err := Index(i)
	if err != nil {
		return "", err
	}
	return "_" + strconv.Itoa(n), nil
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
			return 0, fmt.Errorf("gomarkers: %v is not the index of an argument", i)
		}
		n = int(i)
	case json.Number:
		m, err := strconv.Atoi(string(i))
		if err != nil {
			return 0, fmt.Errorf("gomarkers: %v is not the index of an argument", i)
		}
		n = m
	default:
		return 0, fmt.Errorf("gomarkers: %v is not the index of an argument", i)
	}
	if n < 0 {
		return 0, fmt.Errorf("gomarkers: %d is not the index of an argument", n)
	}
	return n, nil
}

func atomSource(a any) (string, error) {
	obj, ok := a.(map[string]any)
	if !ok {
		return "", fmt.Errorf("gomarkers.Render: an atom is an object of text and holes, not %v", a)
	}
	text, err := texts(obj["text"])
	if err != nil {
		return "", err
	}
	hs, err := list(obj["holes"])
	if err != nil {
		return "", err
	}
	if len(text) != len(hs)+1 {
		return "", fmt.Errorf("gomarkers.Render: an atom has one piece of text more than holes: %v", a)
	}
	holes := make([]int, len(hs))
	for i, h := range hs {
		if holes[i], err = Index(h); err != nil {
			return "", err
		}
	}
	return Source(text, holes), nil
}

func texts(x any) ([]string, error) {
	switch x := x.(type) {
	case []string:
		return x, nil
	case []any:
		out := make([]string, len(x))
		for i, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, fmt.Errorf("gomarkers.Render: the text of an atom is strings, not %v", x)
			}
			out[i] = s
		}
		return out, nil
	}
	return nil, fmt.Errorf("gomarkers.Render: the text of an atom is strings, not %v", x)
}

func onlyKey(form any) (string, any, error) {
	obj, ok := form.(map[string]any)
	if !ok || len(obj) != 1 {
		return "", nil, fmt.Errorf("gomarkers.Render: a form or a term is an object of one key, not %v", form)
	}
	for k, v := range obj {
		return k, v, nil
	}
	panic("unreachable")
}

// list is x, a list of a form, as a []any.
func list(x any) ([]any, error) {
	v := reflect.ValueOf(x)
	if x == nil || v.Kind() != reflect.Slice {
		return nil, fmt.Errorf("gomarkers.Render: the arguments of a construct are a list, not %v", x)
	}
	out := make([]any, v.Len())
	for i := range out {
		out[i] = v.Index(i).Interface()
	}
	return out, nil
}
