package gomarkers

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
)

// Lift is the FORM source spells, its arguments primed as primed says: a
// marker, or a conjunction of markers and other atoms, holding a marker or
// not; ok is false for any
// other source, an opaque atom. A call of the marker package anywhere in
// source whose arguments are not of the shape of what it spells is an
// error, a *MarkerError: the package is reserved for markers
// (docs/NO_BUILTIN_SYNTAX.md, Soundness).
func Lift(source string, primed []bool) (form forms.Form, ok bool, err error) {
	e, perr := parser.ParseExpr(source)
	if perr != nil {
		return nil, false, nil
	}
	if err := checkCalls(source, e); err != nil {
		return nil, false, err
	}
	e = unparen(e)
	if !isMarker(e) && !isAnd(e) {
		return nil, false, nil
	}
	l := &lifter{source: source, primed: primed}
	defer func() {
		if r := recover(); r != nil {
			if _, no := r.(notAMarker); !no {
				panic(r)
			}
			form, ok, err = nil, false, &MarkerError{Atom: source, Call: source, Want: r.(notAMarker).want}
		}
	}()
	return l.form(e), true, nil
}

// MarkerError is an atom, Atom, calling the marker package by Call, whose
// arguments are not of the shape Want of the function it calls.
type MarkerError struct {
	Atom, Call, Want string
}

func (e *MarkerError) Error() string {
	return fmt.Sprintf("the atom %q calls %s, which is no marker of the Go glue: want %s", e.Atom, e.Call, e.Want)
}

// Signature is the shape of a marker of c, as an error names it.
func (c Construct) Signature() string {
	words := make([]string, len(c.Shapes))
	for i, s := range c.Shapes {
		words[i] = strings.ToUpper(string(s))
		if i >= len(c.Shapes)-c.row.Optional {
			words[i] += "?"
		}
	}
	if c.HasRest() {
		rest := strings.ToUpper(string(c.Rest)) + "..."
		if c.Least > 0 {
			rest += fmt.Sprintf(" (at least %d)", c.Least)
		}
		words = append(words, rest)
	}
	return Package + "." + c.Spelling + "(" + strings.Join(words, ", ") + ")"
}

// literalSpellings are the functions of the marker package spelling a
// literal.
var literalSpellings = []string{"Int", "Float", "Str", "Bool", "Tup", "Dict"}

// checkCalls is a *MarkerError for the first call of the marker package in
// e, of the atom source, whose arguments are not of its shape: a construct
// of its construct's; Names, holes, and Pairs, Names of two, standing as
// the argument of a construct; a literal function, literals.
func checkCalls(source string, e ast.Expr) error {
	asArgument := map[*ast.CallExpr]bool{}
	var err error
	ast.Inspect(e, func(n ast.Node) bool {
		x, isExpr := n.(ast.Expr)
		if err != nil || !isExpr {
			return err == nil
		}
		call, spelling, ok := packageCall(x)
		if !ok {
			return true
		}
		if want, bad := checkCall(call, spelling, asArgument); bad {
			err = &MarkerError{Atom: source, Call: source[call.Pos()-1 : call.End()-1], Want: want}
		}
		return err == nil
	})
	return err
}

// checkCall is the shape call, a call of the marker package's function
// spelling, is not of, and true; asArgument holds the calls of Names and
// Pairs standing as a construct's argument, and gains those of call.
func checkCall(call *ast.CallExpr, spelling string, asArgument map[*ast.CallExpr]bool) (string, bool) {
	names := Package + "." + namesSpelling + "(HOLE, ...), the argument of a construct"
	pairs := Package + "." + pairsSpelling + "(" + Package + "." + namesSpelling + "(HOLE, HOLE), ...), the argument of a construct"
	if c, ok := ConstructBySpelling(spelling); ok {
		shapes, ok := c.shapes(len(call.Args))
		if !ok || call.Ellipsis.IsValid() {
			return c.Signature(), true
		}
		if fixed, ok := c.bindingsAt(); ok {
			seen := map[int]bool{}
			for i := fixed; i < len(call.Args); i += 2 {
				h, ok := hole(call.Args[i])
				if ok && seen[h] {
					return c.Signature() + ", each hole bound once", true
				}
				seen[h] = true
			}
		}
		for i, a := range call.Args {
			switch shapes[i] {
			case ShapeString:
				if !isString(a) {
					return c.Signature(), true
				}
			case ShapeHole:
				if _, ok := hole(a); !ok {
					return c.Signature(), true
				}
			case ShapeHoles, ShapePairs:
				want := namesSpelling
				if shapes[i] == ShapePairs {
					want = pairsSpelling
				}
				arg, s, ok := packageCall(a)
				if !ok || s != want {
					return c.Signature(), true
				}
				asArgument[arg] = true
			}
		}
		return "", false
	}
	switch {
	case spelling == namesSpelling:
		if !asArgument[call] || call.Ellipsis.IsValid() {
			return names, true
		}
		for _, a := range call.Args {
			if _, ok := hole(a); !ok {
				return names, true
			}
		}
		return "", false
	case spelling == pairsSpelling:
		if !asArgument[call] || call.Ellipsis.IsValid() {
			return pairs, true
		}
		for _, a := range call.Args {
			pair, s, ok := packageCall(a)
			if !ok || s != namesSpelling || len(pair.Args) != 2 {
				return pairs, true
			}
			asArgument[pair] = true
		}
		return "", false
	case slices.Contains(literalSpellings, spelling):
		if _, ok := literal(call); !ok {
			return Package + "." + spelling + " of a literal", true
		}
		return "", false
	}
	return "a construct of the marker package", true
}

func isString(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	_, err := strconv.Unquote(lit.Value)
	return err == nil
}

// notAMarker is a call of the marker package that is no marker: of no
// construct, or with arguments not of its construct's shape.
type notAMarker struct{ want string }

// aConstruct is what a notAMarker of no construct, or of arguments not of its
// construct's shape, wants.
const aConstruct = "a construct of the marker package"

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

type lifter struct {
	source string
	primed []bool
}

func (l *lifter) form(e ast.Expr) forms.Form {
	e = unparen(e)
	if isMarker(e) {
		return l.construct(e)
	}
	if isAnd(e) {
		var fs []any
		for _, o := range operands(e) {
			fs = append(fs, l.operand(o))
		}
		return forms.Of(forms.And, fs)
	}
	return forms.Of(forms.Atom, l.atom(e))
}

// operand is the form of the operand o of a conjunction: a disjunction
// keeps the parentheses it is written in, without which it would not
// stand as a conjunct.
func (l *lifter) operand(o ast.Expr) forms.Form {
	if b, ok := unparen(o).(*ast.BinaryExpr); ok && b.Op == token.LOR {
		return forms.Of(forms.Atom, l.atom(o))
	}
	return l.form(o)
}

func (l *lifter) atom(e ast.Expr) map[string]any {
	text, holes := Split(l.source[e.Pos()-1 : e.End()-1])
	return map[string]any{"text": text, "holes": holes, "primed": slices.Clone(l.primed)}
}

func (l *lifter) term(e ast.Expr) map[string]any {
	if h, ok := hole(e); ok {
		return forms.Of(forms.Arg, h)
	}
	if _, spelling, ok := packageCall(unparen(e)); ok {
		if c, ok := ConstructBySpelling(spelling); ok && c.Term {
			return l.arguments(c, unparen(e))
		}
	}
	if v, ok := literal(e); ok {
		return forms.Of(forms.Value, v)
	}
	return forms.Of(forms.Term, l.atom(unparen(e)))
}

func (l *lifter) construct(e ast.Expr) forms.Form {
	_, spelling, _ := packageCall(e)
	c, ok := ConstructBySpelling(spelling)
	if !ok {
		panic(notAMarker{want: aConstruct})
	}
	if c.Term {
		panic(notAMarker{want: c.Signature() + ", a TERM, where a TERM stands"})
	}
	return l.arguments(c, e)
}

// arguments is the construct c of the call e with its arguments lifted.
func (l *lifter) arguments(c Construct, e ast.Expr) forms.Form {
	call, _, _ := packageCall(e)
	if call.Ellipsis.IsValid() {
		panic(notAMarker{want: aConstruct})
	}
	shapes, ok := c.shapes(len(call.Args))
	if !ok {
		panic(notAMarker{want: aConstruct})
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
	if fixed, ok := c.bindingsAt(); ok {
		args = l.bindings(args, fixed)
	}
	if c.Fields == nil {
		return forms.Form{c.Name: args}
	}
	fields := map[string]any{}
	for i, a := range args {
		fields[c.Fields[i]] = a
	}
	return forms.Form{c.Name: fields}
}

// bindings are args, from the index fixed a HOLE and a TERM for each
// binding, with those as the list of bindings in their place, each hole
// primed as the atom's argument is.
func (l *lifter) bindings(args []any, fixed int) []any {
	bs := []any{}
	for i := fixed; i+1 < len(args); i += 2 {
		h := args[i].(int)
		bs = append(bs, map[string]any{"hole": h, "primed": h < len(l.primed) && l.primed[h], "term": args[i+1]})
	}
	return append(slices.Clone(args[:fixed]), bs)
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
		panic(notAMarker{want: aConstruct})
	}
	return h
}

// spelledBy are the arguments of e when it is a call of the marker
// package's function spelling, else a panic of notAMarker.
func spelledBy(e ast.Expr, spelling string) []ast.Expr {
	call, s, ok := packageCall(e)
	if !ok || s != spelling || call.Ellipsis.IsValid() {
		panic(notAMarker{want: aConstruct})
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
			panic(notAMarker{want: aConstruct})
		}
		out = append(out, p)
	}
	return out
}

func stringOf(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		panic(notAMarker{want: aConstruct})
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		panic(notAMarker{want: aConstruct})
	}
	return s
}

// literal is the value e is, as Render writes a literal, as encoding/json
// decodes it with UseNumber; ok is false for any other expression.
func literal(e ast.Expr) (any, bool) {
	call, spelling, ok := packageCall(e)
	if !ok || call.Ellipsis.IsValid() {
		return nil, false
	}
	switch spelling {
	case "Int", "Float":
		if len(call.Args) != 1 {
			return nil, false
		}
		text, ok := number(call.Args[0])
		if !ok {
			return nil, false
		}
		if spelling == "Int" {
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
