package gomarkers

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
)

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
	c, ok := ConstructBySpelling(spelling)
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
