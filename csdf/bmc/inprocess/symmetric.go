package inprocess

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gosymmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Parsed is a Module read for symmetry reduction: its files and those of
// the definitions, parsed once, and the functions an expression may call.
type Parsed struct {
	sources []Source
	files   []*ast.File
	fset    *token.FileSet
	// defs are the definitions, which an atom may call; functions those
	// and the functions of the module, which the module may call.
	defs, functions gosymmetry.Defs
}

// Parse is m read for symmetry reduction.
func (m Module) Parse() (Parsed, error) {
	files, fset, err := parsed(m.Sources)
	if err != nil {
		return Parsed{}, fmt.Errorf("inprocess.Module.Parse: %w", err)
	}
	defs, _, err := parsed(m.Defs)
	if err != nil {
		return Parsed{}, fmt.Errorf("inprocess.Module.Parse: %w", err)
	}
	return Parsed{sources: m.Sources, files: files, fset: fset, defs: gosymmetry.DefsOf(defs...),
		functions: gosymmetry.DefsOf(slices.Concat(defs, files)...)}, nil
}

// Symmetry is the symmetry reduction of a walk asking p: of the atoms
// (AtomTellsApart), the checks module (TellsApart) and its functions of
// the environment (EnvironmentTellsApart).
func (p Parsed) Symmetry() *explore.Symmetry {
	return &explore.Symmetry{TellsApart: p.AtomTellsApart, ModuleTellsApart: p.TellsApart, EnvironmentTellsApart: p.EnvironmentTellsApart}
}

// AtomTellsApart is how atom tells apart two IDs of a group of groups, its
// arguments params ranging over them and its arguments maps keyed by
// them, read as Go with the definitions of p (gosymmetry.TellsApart), or
// "": explore.TellsApart of the Go glue.
func (p Parsed) AtomTellsApart(atom clause.AtomWire, params, maps []int, h explore.Holding[int], groups [][]string) (string, error) {
	expr, err := parser.ParseExpr(goSource(atom))
	if err != nil {
		return "", fmt.Errorf("inprocess.AtomTellsApart: the atom %q is no Go expression: %w", Key(atom), err)
	}
	_, how, found := gosymmetry.TellsApart(expr, holding(hole, params, maps, h), groups, p.defs)
	if !found {
		return "", nil
	}
	return holeName.ReplaceAllString(how, "argument $1") + ", so the IDs are not interchangeable", nil
}

// TellsApart is where and how a file of the module tells apart two IDs of
// a group of groups, the names it reads ranging over them and the maps
// keyed by them, read as Go with the definitions and the functions of the
// module (gosymmetry.TellsApart), or "": explore.ModuleTellsApart of the
// Go glue. A module of no file is refused: nothing could be read of it.
func (p Parsed) TellsApart(names, maps []string, h explore.Holding[string], groups [][]string) (string, error) {
	if len(p.files) == 0 {
		return "", errors.New("inprocess.Parsed.TellsApart: symmetry reduction reads the files of the checks module to check SYMMETRIC, and it was given none")
	}
	for i, f := range p.files {
		if pos, how, found := gosymmetry.TellsApart(f, holding(func(n string) string { return n }, names, maps, h), groups, p.functions); found {
			return fmt.Sprintf("%s:%d: %s, so the IDs are not interchangeable", p.sources[i].Path, p.fset.Position(pos).Line, how), nil
		}
	}
	return "", nil
}

// EnvironmentTellsApart is how the function of the environment fn tells
// apart two IDs of a group of groups, its arguments holding what kinds
// says, read as Go with the definitions and the functions of the module
// (gosymmetry.FuncTellsApart): explore.EnvironmentTellsApart of the Go
// glue. read is false when the module gives fn by no body it reads: a
// key fn of a composite literal whose value is checks.Decide or
// checks.Apply of a function literal or of a function the definitions or
// the module declare.
func (p Parsed) EnvironmentTellsApart(fn string, kinds []explore.Kind, fields, scalarFields []string, groups [][]string) (why string, read bool, err error) {
	body, err := givenBody(p.files, fn, p.functions)
	if err != nil {
		return "", false, err
	}
	if body == nil {
		return "", false, nil
	}
	return gosymmetry.FuncTellsApart(body, kinds, setOrNil(fields), setOrNil(scalarFields), groups, p.functions), true, nil
}

// givenBody is the function the files give fn by, a *ast.FuncLit or a
// *ast.FuncDecl of functions, or nil; more than one is an error, since
// which the module gives cannot be told.
func givenBody(files []*ast.File, fn string, functions gosymmetry.Defs) (ast.Node, error) {
	var found []ast.Node
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			if key, ok := kv.Key.(*ast.BasicLit); !ok || key.Kind != token.STRING {
				return true
			} else if s, err := strconv.Unquote(key.Value); err != nil || s != fn {
				return true
			}
			call, ok := kv.Value.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			if name := calledName(call.Fun); name != "Decide" && name != "Apply" {
				return true
			}
			switch a := call.Args[0].(type) {
			case *ast.FuncLit:
				found = append(found, a)
			case *ast.Ident, *ast.SelectorExpr:
				if d := functions[calledName(a)]; d != nil {
					found = append(found, d)
				}
			}
			return true
		})
	}
	switch len(found) {
	case 0:
		return nil, nil
	case 1:
		return found[0], nil
	}
	return nil, fmt.Errorf("inprocess.Parsed.EnvironmentTellsApart: the checks module gives the function of the environment %q by %d bodies, and symmetry reduction cannot tell which it reads; give it once", fn, len(found))
}

// calledName is the name e names: f of f or of pkg.f.
func calledName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	}
	return ""
}

// parsed are the Go files sources, by the file set of their positions.
func parsed(sources []Source) ([]*ast.File, *token.FileSet, error) {
	fset := token.NewFileSet()
	files := make([]*ast.File, len(sources))
	for i, src := range sources {
		f, err := parser.ParseFile(fset, src.Path, src.Text, parser.SkipObjectResolution)
		if err != nil {
			return nil, nil, err
		}
		files[i] = f
	}
	return files, fset, nil
}

// goSource is the Go expression atom is, its hole of argument N read as
// _N.
func goSource(a clause.AtomWire) string {
	var b strings.Builder
	b.WriteString(a.Text[0])
	for i, h := range a.Holes {
		b.WriteString("_" + strconv.Itoa(h))
		b.WriteString(a.Text[i+1])
	}
	return b.String()
}

// hole is the name goSource gives the argument i, _i.
func hole(i int) string { return "_" + strconv.Itoa(i) }

// holding is what gosymmetry reads of params, maps and h, each argument
// named by name: a param an ID itself when h lists it in Scalars, or h
// lists none, a map holding one in its values when h lists it in Valued,
// or lists none; the fields h lists, every field when it lists none.
func holding[A comparable](name func(A) string, params, maps []A, h explore.Holding[A]) gosymmetry.Holding {
	out := gosymmetry.Holding{Kinds: map[string]gosymmetry.Kind{}, Why: map[string]string{}, Fields: setOrNil(h.Fields), ScalarFields: setOrNil(h.ScalarFields)}
	for _, a := range maps {
		n := name(a)
		switch {
		case h.Valued != nil && !slices.Contains(h.Valued, a):
			out.Kinds[n], out.Why[n] = gosymmetry.Map, n+" is a map keyed by IDs"
		case h.Records != nil && slices.Contains(h.Records, a):
			out.Kinds[n], out.Why[n] = gosymmetry.RecordValued, n+" is a map keyed by IDs whose values are records that may hold one"
		case h.Valued != nil:
			out.Kinds[n], out.Why[n] = gosymmetry.Valued, n+" is a map keyed by IDs whose values may be one"
		default:
			out.Kinds[n], out.Why[n] = gosymmetry.Valued, n+" is a map keyed by IDs whose values may be one, as nothing says not"
		}
	}
	for _, a := range params {
		n := name(a)
		switch {
		case h.Scalars == nil:
			out.Kinds[n], out.Why[n] = gosymmetry.Scalar, n+" may be an ID, as nothing says not"
		case slices.Contains(h.Scalars, a):
			out.Kinds[n], out.Why[n] = gosymmetry.Scalar, n+" may be an ID"
		default:
			out.Kinds[n], out.Why[n] = gosymmetry.Carry, n+" may hold an ID"
		}
	}
	return out
}

// setOrNil is the set of names, nil when names is.
func setOrNil(names []string) map[string]bool {
	if names == nil {
		return nil
	}
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

// holeName is a hole of an atom as goSource writes it, _N.
var holeName = regexp.MustCompile(`\b_([0-9]+)\b`)
