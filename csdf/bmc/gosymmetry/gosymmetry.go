// Package gosymmetry reads Go source as csdfbmc.formal.tells_apart reads
// Python: whether it tells apart two IDs of a group that symmetry
// reduction would rename (docs/GO_GLUE.md, SYMMETRIC).
package gosymmetry

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strconv"
)

// ordering are the functions of csdf/bmc/spec that order two values, and
// sorting those that order the values of a collection.
var (
	ordering = []string{"Lt", "Le", "Gt", "Ge", "Cmp"}
	sorting  = []string{"Sort", "Sorted", "Min", "Max"}
)

// TellsApart is where and how the Go source node tells two IDs of a group
// of groups apart, the names params ranging over them and the maps keyed
// by them; found is false when it does not. As csdfbmc.formal.tells_apart
// reads Python: a string constant naming one ID does, unless it is an
// argument of a call or an element of a composite literal listing every
// ID of its group, as a domain does (checks.Listed(Str("a"), Str("b")));
// so does an ID ordered by Lt, Le, Gt, Ge or Cmp, or by <, <=, >, >=, and a
// Sort, Sorted, Min or Max over an ID or such a map. A name is an
// identifier, or a string key a binding is indexed by (b["x"]). The check
// is syntactic, and does not follow a value through a helper.
func TellsApart(node ast.Node, params, maps map[string]bool, groups [][]string) (pos token.Pos, how string, found bool) {
	values := map[string]bool{}
	for _, g := range groups {
		for _, id := range g {
			values[id] = true
		}
	}
	skip := map[ast.Node]bool{}
	ast.Inspect(node, func(n ast.Node) bool {
		var elems []ast.Expr
		switch n := n.(type) {
		case *ast.CallExpr:
			elems = n.Args
		case *ast.CompositeLit:
			elems = n.Elts
		default:
			return true
		}
		listed := map[string]bool{}
		for _, e := range elems {
			if s, ok := stringConstant(e); ok {
				listed[s] = true
			}
		}
		for _, g := range groups {
			if !slices.ContainsFunc(g, func(id string) bool { return !listed[id] }) {
				for _, e := range elems {
					skip[e] = true
				}
			}
		}
		return true
	})
	symmetric := func(e ast.Expr) (string, bool) {
		name, ok := nameOf(e)
		return name, ok && (params[name] || maps[name])
	}
	param := func(e ast.Expr) (string, bool) {
		name, ok := nameOf(e)
		return name, ok && params[name]
	}
	ast.Inspect(node, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		if e, ok := n.(ast.Expr); ok && skip[e] {
			return false
		}
		switch n := n.(type) {
		case *ast.BasicLit:
			if s, ok := stringConstant(n); ok && values[s] {
				pos, how, found = n.Pos(), fmt.Sprintf("the constant %s names one symmetric ID", strconv.Quote(s)), true
			}
		case *ast.BinaryExpr:
			if n.Op == token.LSS || n.Op == token.LEQ || n.Op == token.GTR || n.Op == token.GEQ {
				for _, operand := range []ast.Expr{n.X, n.Y} {
					if name, ok := param(operand); ok {
						pos, how, found = n.Pos(), name+" is ordered", true
						return false
					}
				}
			}
		case *ast.CallExpr:
			fn := funcName(n.Fun)
			if slices.Contains(ordering, fn) {
				for _, a := range n.Args {
					if name, ok := param(a); ok {
						pos, how, found = n.Pos(), name+" is ordered", true
						return false
					}
				}
			}
			if slices.Contains(sorting, fn) {
				ast.Inspect(n, func(m ast.Node) bool {
					if e, ok := m.(ast.Expr); ok && !found {
						if name, ok := symmetric(e); ok {
							pos, how, found = n.Pos(), fn+" orders "+name, true
						}
					}
					return !found
				})
			}
		}
		return !found
	})
	return pos, how, found
}

// stringConstant is the string e is a constant of: a string literal, or a
// call of one argument that is one (Str("a")).
func stringConstant(e ast.Expr) (string, bool) {
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
		e = c.Args[0]
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// nameOf is the name e reads: an identifier, or the string key a binding
// is indexed by.
func nameOf(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name, true
	case *ast.IndexExpr:
		if lit, ok := e.Index.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			s, err := strconv.Unquote(lit.Value)
			return s, err == nil
		}
	}
	return "", false
}

// funcName is the name of the function fun calls: f of f(...) or of
// pkg.f(...).
func funcName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}
