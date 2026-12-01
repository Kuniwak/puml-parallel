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

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gosymmetry"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
)

// AtomTellsApart is how atom tells apart two IDs of a group of groups, its
// arguments params ranging over them and its arguments maps keyed by
// them, read as Go with the definitions of m (gosymmetry.TellsApart), or
// "": explore.TellsApart of the Go glue.
func (m Module) AtomTellsApart(atom clause.AtomWire, params, maps []int, groups [][]string) (string, error) {
	expr, err := parser.ParseExpr(goSource(atom))
	if err != nil {
		return "", fmt.Errorf("inprocess.AtomTellsApart: the atom %q is no Go expression: %w", Key(atom), err)
	}
	defs, _, err := parsed(m.Defs)
	if err != nil {
		return "", fmt.Errorf("inprocess.AtomTellsApart: %w", err)
	}
	_, how, found := gosymmetry.TellsApart(expr, holes(params), holes(maps), groups, gosymmetry.DefsOf(defs...))
	if !found {
		return "", nil
	}
	return holeName.ReplaceAllString(how, "argument $1") + ", so the IDs are not interchangeable", nil
}

// TellsApart is where and how a file of m tells apart two IDs of a group
// of groups, the names it reads ranging over them and the maps keyed by
// them, read as Go with the definitions and the functions of the module
// (gosymmetry.TellsApart), or "": explore.ModuleTellsApart of the Go glue.
// A module of no file is refused: nothing could be read of it.
func (m Module) TellsApart(names, maps []string, groups [][]string) (string, error) {
	if len(m.Sources) == 0 {
		return "", errors.New("inprocess.Module.TellsApart: symmetry reduction reads the files of the checks module to check SYMMETRIC, and it was given none")
	}
	files, fset, err := parsed(m.Sources)
	if err != nil {
		return "", fmt.Errorf("inprocess.Module.TellsApart: %w", err)
	}
	defs, _, err := parsed(m.Defs)
	if err != nil {
		return "", fmt.Errorf("inprocess.Module.TellsApart: %w", err)
	}
	functions := gosymmetry.DefsOf(slices.Concat(defs, files)...)
	for i, f := range files {
		if pos, how, found := gosymmetry.TellsApart(f, setOf(names), setOf(maps), groups, functions); found {
			return fmt.Sprintf("%s:%d: %s, so the IDs are not interchangeable", m.Sources[i].Path, fset.Position(pos).Line, how), nil
		}
	}
	return "", nil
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

func holes(indices []int) map[string]bool {
	out := make(map[string]bool, len(indices))
	for _, i := range indices {
		out["_"+strconv.Itoa(i)] = true
	}
	return out
}

func setOf(names []string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

// holeName is a hole of an atom as goSource writes it, _N.
var holeName = regexp.MustCompile(`\b_([0-9]+)\b`)
