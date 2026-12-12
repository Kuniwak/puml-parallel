// Package boundaries is the truth structure of a guard atom of the Go
// glue (docs/GLUE_COMMANDS.md, Boundaries), shared by the glue, which
// answers it, and the compiler, which emits the value of each of its
// leaves.
package boundaries

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
)

// Tree is a TREE of the boundaries request: exactly one of Or, And, Not
// and Leaf is set.
type Tree struct {
	Or   []Tree `json:"or,omitempty"`
	And  []Tree `json:"and,omitempty"`
	Not  *Tree  `json:"not,omitempty"`
	Leaf *Leaf  `json:"leaf,omitempty"`
}

// Leaf is a condition of a Tree: its source as an atom whose holes are
// the guard's, and its points, nil when the glue cannot tell them.
type Leaf struct {
	Atom   clause.AtomWire `json:"atom"`
	Points []Point         `json:"points"`
}

// Point is a valuation of the holes on the boundary of a leaf and one just
// off it, a hole the leaf does not read nil.
type Point struct {
	Off []any `json:"off"`
	On  []any `json:"on"`
}

// Of is the TREE of a guard atom (docs/GLUE_COMMANDS.md,
// Boundaries), nil for a post, which is no decision, and for an atom that
// is no Go expression: ||, && and ! are the tree, a membership In(x,
// Tup(c, d)) of literals the || of Eq(x, c) and Eq(x, d), any other
// expression a leaf. A leaf has points when it compares a hole with a
// literal by Eq, Ne, Lt, Le, Gt or Ge, the holes it does not read null; it
// has none otherwise, as the glue cannot tell them. Every leaf has its
// source as an atom whose holes are the atom's.
func Of(atom clause.AtomWire, role string) *Tree {
	if role != "guard" {
		return nil
	}
	source := markers.Source(atom.Text, atom.Holes)
	e, err := parser.ParseExpr(source)
	if err != nil {
		return nil
	}
	b := boundary{source: source, primed: atom.Primed, strings: map[int][]string{}}
	ast.Inspect(e, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok {
			if h, lit, _, ok := b.comparison(x); ok {
				if s, ok := lit.(string); ok && !slices.Contains(b.strings[h], s) {
					b.strings[h] = append(b.strings[h], s)
				}
			}
		}
		return true
	})
	t := b.tree(e)
	return &t
}

// boundary reads the tree of source, whose arguments are primed as primed
// says; strings are, per hole, the strings the atom compares it with, the
// only values of an enumeration the glue knows.
type boundary struct {
	source  string
	primed  []bool
	strings map[int][]string
}

func (b boundary) tree(e ast.Expr) Tree {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.LOR || x.Op == token.LAND {
			operands := slices.Concat(b.operands(x.X, x.Op), b.operands(x.Y, x.Op))
			if x.Op == token.LAND {
				return Tree{And: operands}
			}
			return Tree{Or: operands}
		}
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			not := b.tree(x.X)
			return Tree{Not: &not}
		}
	case *ast.CallExpr:
		if subject, lits, ok := membership(x); ok {
			var leaves []Tree
			for _, l := range lits {
				leaves = append(leaves, b.leaf("Eq("+b.text(subject)+", "+b.text(l)+")"))
			}
			return Tree{Or: leaves}
		}
	}
	return b.leaf(b.text(e))
}

// operands are the trees of the operands of e, flattened while it is of
// the operator op.
func (b boundary) operands(e ast.Expr, op token.Token) []Tree {
	if x, ok := ast.Unparen(e).(*ast.BinaryExpr); ok && x.Op == op {
		return slices.Concat(b.operands(x.X, op), b.operands(x.Y, op))
	}
	return []Tree{b.tree(e)}
}

func (b boundary) text(e ast.Expr) string { return b.source[e.Pos()-1 : e.End()-1] }

// leaf is the leaf of the source, its points those of the comparison it is.
func (b boundary) leaf(source string) Tree {
	text, holes := markers.Split(source)
	l := Leaf{Atom: clause.AtomWire{Text: text, Holes: holes, Primed: b.primed}}
	if e, err := parser.ParseExpr(source); err == nil {
		l.Points = b.points(e)
	}
	return Tree{Leaf: &l}
}

// off is, per comparison of a hole with an integer c, the step from c, on
// the boundary, to the integer just off it, on the other side.
var off = map[string]int64{"Eq": 1, "Ne": 1, "Lt": -1, "Le": 1, "Gt": 1, "Ge": -1}

// flipped is the comparison of the operands swapped.
var flipped = map[string]string{"Lt": "Gt", "Gt": "Lt", "Le": "Ge", "Ge": "Le", "Eq": "Eq", "Ne": "Ne"}

// points are the valuations on and off the boundary of the comparison e,
// nil when e is none the glue can tell.
func (b boundary) points(e ast.Expr) []Point {
	h, lit, fn, ok := b.comparison(e)
	if !ok {
		return nil
	}
	var pairs [][2]any
	switch c := lit.(type) {
	case *big.Int:
		pairs = [][2]any{{c, new(big.Int).Add(c, big.NewInt(off[fn]))}}
	case bool:
		if fn == "Eq" || fn == "Ne" {
			pairs = [][2]any{{c, !c}}
		}
	case string:
		if fn == "Eq" || fn == "Ne" {
			for _, s := range b.strings[h] {
				if s != c {
					pairs = append(pairs, [2]any{c, s})
				}
			}
		}
	}
	if pairs == nil {
		return nil
	}
	out := make([]Point, len(pairs))
	for i, p := range pairs {
		out[i] = Point{On: b.valuation(h, p[0]), Off: b.valuation(h, p[1])}
	}
	return out
}

// valuation gives the hole h v, every other argument null.
func (b boundary) valuation(h int, v any) []any {
	out := make([]any, len(b.primed))
	out[h] = v
	return out
}

// comparison is the hole, the literal and the comparison of e comparing a
// hole with a literal, the hole on the left; ok is false for any other e.
func (b boundary) comparison(e ast.Expr) (hole int, lit any, fn string, ok bool) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(call.Args) != 2 {
		return 0, nil, "", false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok || flipped[id.Name] == "" {
		return 0, nil, "", false
	}
	fn = id.Name
	left, right := call.Args[0], call.Args[1]
	if _, isHole := holeOf(right); isHole {
		left, right, fn = right, left, flipped[fn]
	}
	h, isHole := holeOf(left)
	if !isHole || h >= len(b.primed) {
		return 0, nil, "", false
	}
	v, ok := literal(right)
	if !ok {
		return 0, nil, "", false
	}
	return h, v, fn, true
}

// holeOf is the argument the hole e reads.
func holeOf(e ast.Expr) (int, bool) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok || len(id.Name) < 2 || id.Name[0] != '_' {
		return 0, false
	}
	n, err := strconv.Atoi(id.Name[1:])
	return n, err == nil
}

// literal is the value of Int(c), Bool(b) or Str(s) e is.
func literal(e ast.Expr) (any, bool) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return nil, false
	}
	arg := ast.Unparen(call.Args[0])
	switch id.Name {
	case "Int":
		sign := ""
		if u, ok := arg.(*ast.UnaryExpr); ok && u.Op == token.SUB {
			sign, arg = "-", u.X
		}
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return nil, false
		}
		n, ok := new(big.Int).SetString(sign+lit.Value, 0)
		return n, ok
	case "Bool":
		x, ok := arg.(*ast.Ident)
		if !ok || x.Name != "true" && x.Name != "false" {
			return nil, false
		}
		return x.Name == "true", true
	case "Str":
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return nil, false
		}
		s, err := strconv.Unquote(lit.Value)
		return s, err == nil
	}
	return nil, false
}

// membership is the subject and the literals of In(x, Tup(c, ...)) e is.
func membership(e *ast.CallExpr) (ast.Expr, []ast.Expr, bool) {
	id, ok := e.Fun.(*ast.Ident)
	if !ok || id.Name != "In" || len(e.Args) != 2 {
		return nil, nil, false
	}
	tup, ok := ast.Unparen(e.Args[1]).(*ast.CallExpr)
	if !ok {
		return nil, nil, false
	}
	if t, ok := tup.Fun.(*ast.Ident); !ok || t.Name != "Tup" || len(tup.Args) == 0 {
		return nil, nil, false
	}
	for _, a := range tup.Args {
		if _, ok := literal(a); !ok {
			return nil, nil, false
		}
	}
	return e.Args[0], tup.Args, true
}

// Leaves are the atoms of the leaves of t, in the order of
// guardtree.LeafPaths: those of its operands in order, then of what it
// negates.
func Leaves(t Tree) []clause.AtomWire {
	if t.Leaf != nil {
		return []clause.AtomWire{t.Leaf.Atom}
	}
	var out []clause.AtomWire
	for _, sub := range slices.Concat(t.Or, t.And) {
		out = append(out, Leaves(sub)...)
	}
	if t.Not != nil {
		out = append(out, Leaves(*t.Not)...)
	}
	return out
}
