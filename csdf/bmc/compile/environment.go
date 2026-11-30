package compile

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// EnvironmentError is an ENVIRONMENT of the checks module whose keys the
// compiler cannot read from its source, at File:Line, and why.
type EnvironmentError struct {
	File   string
	Line   int
	Reason string
}

func (e *EnvironmentError) Error() string {
	return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Reason)
}

// EnvironmentOf are the keys of ENVIRONMENT of the checks module in dir,
// sorted, read from its source: the function Module returns, as its last
// statement, a checks.Module literal naming its fields, whose Environment
// field, if any, is a map literal keyed by string literals. Module is
// declared once.
func EnvironmentOf(dir string) ([]string, error) {
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var fn *ast.FuncDecl
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, d := range file.Decls {
			if d, ok := d.(*ast.FuncDecl); ok && d.Recv == nil && d.Name.Name == "Module" {
				if fn != nil {
					p := fset.Position(d.Pos())
					return nil, &EnvironmentError{File: p.Filename, Line: p.Line, Reason: fmt.Sprintf("Module is declared again; it is declared at %s", fset.Position(fn.Pos()))}
				}
				fn = d
			}
		}
	}
	if fn == nil {
		return nil, &FileError{Dir: dir, Reason: "no function Module"}
	}
	fail := func(n ast.Node, reason string) error {
		p := fset.Position(n.Pos())
		return &EnvironmentError{File: p.Filename, Line: p.Line, Reason: reason}
	}
	const literal = "Module must return a checks.Module literal as its last statement, for the compiler to read the keys of its Environment"
	if fn.Body == nil || len(fn.Body.List) == 0 {
		return nil, fail(fn, literal)
	}
	last := fn.Body.List[len(fn.Body.List)-1]
	ret, ok := last.(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, fail(last, literal)
	}
	lit, ok := ret.Results[0].(*ast.CompositeLit)
	if !ok {
		return nil, fail(ret, literal)
	}
	var keys []string
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return nil, fail(elt, "the checks.Module literal Module returns must name its fields, for the compiler to find Environment")
		}
		if id, ok := kv.Key.(*ast.Ident); !ok || id.Name != "Environment" {
			continue
		}
		env, ok := kv.Value.(*ast.CompositeLit)
		if !ok {
			return nil, fail(kv.Value, "Environment must be a map literal, for the compiler to read its keys")
		}
		for _, e := range env.Elts {
			ekv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				return nil, fail(e, "Environment must be a map literal, for the compiler to read its keys")
			}
			b, ok := ekv.Key.(*ast.BasicLit)
			if !ok || b.Kind != token.STRING {
				return nil, fail(ekv.Key, "a key of Environment must be a string literal, for the compiler to read it")
			}
			k, err := strconv.Unquote(b.Value)
			if err != nil {
				return nil, fail(b, err.Error())
			}
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys, nil
}
