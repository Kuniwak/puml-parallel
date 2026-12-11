package compile

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/goboundaries"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/messages"
)

// Atom is an atom of a diagram as the compiler reads it: as a glue
// receives it, the function of the environment it denotes
// (clause.FunctionOf), whether it is a next-state function, read as the
// records it returns rather than as a guard or a post atom
// (docs/NEXT_STATE_FUNCTIONS.md, Next-state functions), and where it is
// written, the file and the line of its clause, "" and 0 for one drawn
// nowhere.
type Atom struct {
	Wire      clause.AtomWire
	Function  string
	Transform bool
	File      string
	Line      int
}

// Key is a as the compiler compiles it once: its key (inprocess.Key), a
// next-state function's apart from a guard's of the same text.
func (a Atom) Key() string { return fmt.Sprintf("%t %s", a.Transform, inprocess.Key(a.Wire)) }

// at is what a message of a says first: where it is written (At).
func (a Atom) at() string { return At(a.File, a.Line) }

// At is what a message of something written at file:line says first:
// "file:line: ", or nothing for one drawn nowhere, line 0, so that no
// message names a position that does not exist.
func At(file string, line int) string {
	if line == 0 {
		return ""
	}
	return fmt.Sprintf("%s:%d: ", file, line)
}

// AtomError is an atom that is no atom of the Go glue: Atom, its key,
// written at File:Line, and why.
type AtomError struct {
	File   string
	Line   int
	Atom   string
	Reason string
}

func (e *AtomError) Error() string {
	return fmt.Sprintf("%sthe atom %s %s", At(e.File, e.Line), e.Atom, e.Reason)
}

// postShapes is the shapes of a post atom of the glue.
const postShapes = "is no post atom of the Go glue: Eq($x', e), In($x', e), Eq(Tup($x', $y'), e) or In(Tup($x', $y'), e), the left naming every value after the step once and e none"

// holeName is a name an atom's own text may not use.
var holeName = regexp.MustCompile(`\b_[0-9]+\b`)

// source is the Go expression a is, its hole of argument N read as _N.
func source(a clause.AtomWire) string {
	var b strings.Builder
	b.WriteString(a.Text[0])
	for i, h := range a.Holes {
		b.WriteString("_" + strconv.Itoa(h))
		b.WriteString(a.Text[i+1])
	}
	return b.String()
}

// compiled is an atom as the generated source holds it: its parameters,
// and the expression it returns; for a post, whether it allows each
// element (In) and the places of its primed arguments in the tuple of the
// left, nil for one value.
type compiled struct {
	atom   Atom
	params []int
	expr   string
	post   bool
	in     bool
	places []int
}

// Lint is why the Go glue does not read the atom w in a guard, guard
// true, or in a post, without compiling it: it is no Go expression, a
// guard reading a primed argument, a post of no shape the glue reads, or
// it uses a name of a hole; "" when it does read it.
func Lint(w clause.AtomWire, guard bool) string {
	if guard && slices.Contains(w.Primed, true) {
		return "is a guard reading a value after the step, which only a post reads"
	}
	_, err := compileAtom(Atom{Wire: w})
	var e *AtomError
	if errors.As(err, &e) {
		return e.Reason
	}
	return ""
}

// LintFunction is why the Go glue does not read w as a next-state
// function: one reading a value after the step, which it returns instead,
// or no Go expression it compiles; "" when it reads it.
func LintFunction(w clause.AtomWire) string {
	_, err := compileAtom(Atom{Wire: w, Transform: true})
	var e *AtomError
	if errors.As(err, &e) {
		return e.Reason
	}
	return ""
}

func compileAtom(a Atom) (compiled, error) {
	fail := func(reason string) (compiled, error) {
		return compiled{}, &AtomError{File: a.File, Line: a.Line, Atom: strconv.Quote(inprocess.Key(a.Wire)), Reason: reason}
	}
	if a.Transform && slices.Contains(a.Wire.Primed, true) {
		return fail(messages.WhyReadsAfterStep)
	}
	for _, t := range a.Wire.Text {
		if holeName.MatchString(t) {
			return fail("uses a name _N, which stands for a hole")
		}
	}
	src := source(a.Wire)
	e, err := parser.ParseExpr(src)
	if err != nil {
		return fail(fmt.Sprintf("is no Go expression: %v", err))
	}
	c := compiled{atom: a, expr: src}
	var primed []int
	for i, p := range a.Wire.Primed {
		if p {
			primed = append(primed, i)
		} else {
			c.params = append(c.params, i)
		}
	}
	if len(primed) == 0 {
		return c, nil
	}
	c.post = true
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 2 {
		return fail(postShapes)
	}
	fn, ok := call.Fun.(*ast.Ident)
	if !ok || (fn.Name != "Eq" && fn.Name != "In") {
		return fail(postShapes)
	}
	c.in = fn.Name == "In"
	targets, tuple := targetsOf(call.Args[0])
	if targets == nil || !slices.Equal(slices.Sorted(slices.Values(targets)), primed) {
		return fail(postShapes)
	}
	right := call.Args[1]
	reads := false
	ast.Inspect(right, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && slices.Contains(primed, holeIndex(id.Name)) {
			reads = true
		}
		return true
	})
	if reads {
		return fail(postShapes)
	}
	if tuple {
		for _, p := range primed {
			c.places = append(c.places, slices.Index(targets, p))
		}
	}
	c.expr = src[right.Pos()-1 : right.End()-1]
	return c, nil
}

// targetsOf are the arguments the left of a post atom names, _N or
// Tup(_N, ...), each once, and whether it is a tuple; nil for another
// left.
func targetsOf(e ast.Expr) ([]int, bool) {
	if id, ok := e.(*ast.Ident); ok {
		if i := holeIndex(id.Name); i >= 0 {
			return []int{i}, false
		}
		return nil, false
	}
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	if fn, ok := call.Fun.(*ast.Ident); !ok || fn.Name != "Tup" {
		return nil, false
	}
	var out []int
	for _, a := range call.Args {
		id, ok := a.(*ast.Ident)
		if !ok || holeIndex(id.Name) < 0 || slices.Contains(out, holeIndex(id.Name)) {
			return nil, false
		}
		out = append(out, holeIndex(id.Name))
	}
	return out, true
}

// holeIndex is N of the name _N, or -1.
func holeIndex(name string) int {
	if !strings.HasPrefix(name, "_") {
		return -1
	}
	n, err := strconv.Atoi(name[1:])
	if err != nil || n < 0 {
		return -1
	}
	return n
}

// lineWriter writes Go source and counts its lines, so that a //line
// directive can name the place in the file itself again.
type lineWriter struct {
	b     bytes.Buffer
	lines int
	file  string
}

func (w *lineWriter) printf(format string, args ...any) {
	s := fmt.Sprintf(format, args...)
	w.lines += strings.Count(s, "\n")
	w.b.WriteString(s)
}

// back is a //line directive naming the next line in the file itself.
func (w *lineWriter) back() { w.printf("//line %s:%d\n", w.file, w.lines+2) }

// leaves writes csdfLeavesI, of the parameters sig of the guard c, the
// i-th atom: its value and the value of each leaf of its truth structure
// as the Go glue answers it (goboundaries.Of), in order, at its source
// line. It evaluates the tree as Go does the atom, || and && short-circuit,
// so that a leaf the atom would not evaluate is left nil, not evaluated.
func (w *lineWriter) leaves(i int, sig string, c compiled) {
	tree := *goboundaries.Of(c.atom.Wire, "guard")
	next := 0
	body := fmt.Sprintf("return %s, out", leafExpr(tree, &next))
	w.printf("\nfunc csdfLeaves%d(%s) (bool, []*bool) {\n", i, sig)
	w.printf("\tout := make([]*bool, %d)\n", next)
	w.printf("\tleaf := func(k int, v bool) bool {\n\t\tout[k] = &v\n\t\treturn v\n\t}\n")
	if c.atom.Line > 0 {
		w.printf("//line %s:%d\n\t%s\n", c.atom.File, c.atom.Line, body)
		w.back()
	} else {
		w.printf("\t%s\n", body)
	}
	w.printf("}\n")
}

// leafExpr is the Go expression of t, each leaf recording its value at
// its place in the order of goboundaries.Leaves, from *next on.
func leafExpr(t goboundaries.Tree, next *int) string {
	if t.Leaf != nil {
		k := *next
		*next++
		return fmt.Sprintf("leaf(%d, %s)", k, source(t.Leaf.Atom))
	}
	if t.Not != nil {
		return fmt.Sprintf("!(%s)", leafExpr(*t.Not, next))
	}
	op, operands := " || ", t.Or
	if t.And != nil {
		op, operands = " && ", t.And
	}
	parts := make([]string, len(operands))
	for j, o := range operands {
		parts[j] = leafExpr(o, next)
	}
	return "(" + strings.Join(parts, op) + ")"
}

// AtomsFile is the name of the file GenerateAtoms writes, in the package
// of the definitions.
const AtomsFile = "csdf_atoms.go"

// GeneratedAtoms is AtomsFile as GenerateAtoms writes it, Source, and
// the functions of the package of the definitions it declares, by the
// key of their atom (inprocess.Key): Guards those of the guards, each
// func(args []*value.Value) (bool, error), and Posts those of the posts,
// each func(before []*value.Value) ([][]*value.Value, error), and
// Transforms those of the next-state functions, each func(before
// []*value.Value) ([]map[string]*value.Value, error); and by the
// name of their input function, Inputs those of the input functions, each
// func(ins []*value.Value) ([][]*value.Value, error): what CsdfAtoms puts
// in its tables and a model written as code calls.
type GeneratedAtoms struct {
	Source                            []byte
	Guards, Posts, Transforms, Inputs map[string]string
	// Leaves are the functions of the leaves of the guards, by the key of
	// their atom, each func(args []*value.Value) (bool, []*bool, error):
	// the atom's value and the value of each leaf of its truth structure
	// as the Go glue answers it (goboundaries.Of), in the order of
	// goboundaries.Leaves, nil of a leaf the atom does not evaluate, as ||
	// and && short-circuit.
	Leaves map[string]string
}

// GenerateAtoms is the Go source of atoms in the package of the
// definitions: a function per atom, preceded by a //line directive naming
// where it is written when its line is known; for each, a function of the
// tables, recovering any panic of its atom as an error naming the atom and
// where it is written; and CsdfAtoms, its tables. Two atoms of one key are
// compiled once. Each of inputs is a call of the function of the
// definitions of its name, of its inputs, whose value is the collection
// of its valuations (inprocess.Valuations), preceded by a //line
// directive naming where it is first written, and is in the table by its
// name, recovering any panic as an error naming it and where it is.
func GenerateAtoms(atoms []Atom, inputs []Input) (GeneratedAtoms, error) {
	var cs []compiled
	seen := map[string]bool{}
	for _, a := range atoms {
		k := a.Key()
		if seen[k] {
			continue
		}
		seen[k] = true
		c, err := compileAtom(a)
		if err != nil {
			return GeneratedAtoms{}, err
		}
		cs = append(cs, c)
	}
	w := &lineWriter{file: AtomsFile}
	w.printf(`// Code generated by the compiler of the Go glue. DO NOT EDIT.

package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/csdfbuiltin"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// at says whether the instance r is at one of views.
func at(r *value.Value, views ...string) bool { return At(r, views...) }

// The marker package is in every atom's scope, whether it calls it or not.
var _ = csdfbuiltin.Eq
`)
	for i, c := range cs {
		params := make([]string, len(c.params))
		for j, p := range c.params {
			params[j] = "_" + strconv.Itoa(p)
		}
		sig := ""
		if len(params) > 0 {
			sig = strings.Join(params, ", ") + " *value.Value"
		}
		result := "bool"
		if c.post || c.atom.Transform {
			result = "*value.Value"
		}
		w.printf("\nfunc csdfAtom%d(%s) %s {\n", i, sig, result)
		if c.atom.Line > 0 {
			w.printf("//line %s:%d\n\treturn %s\n", c.atom.File, c.atom.Line, c.expr)
			w.back()
		} else {
			w.printf("\treturn %s\n", c.expr)
		}
		w.printf("}\n")
		if !c.post && !c.atom.Transform {
			w.leaves(i, sig, c)
		}
	}
	for i, in := range inputs {
		params := make([]string, in.Inputs)
		for j := range params {
			params[j] = "_" + strconv.Itoa(j)
		}
		sig := ""
		if len(params) > 0 {
			sig = strings.Join(params, ", ") + " *value.Value"
		}
		w.printf("\nfunc csdfInput%d(%s) *value.Value {\n", i, sig)
		call := fmt.Sprintf("%s(%s)", in.Function, strings.Join(params, ", "))
		if in.Line > 0 {
			w.printf("//line %s:%d\n\treturn %s\n", in.File, in.Line, call)
			w.back()
		} else {
			w.printf("\treturn %s\n", call)
		}
		w.printf("}\n")
	}
	out := GeneratedAtoms{Guards: map[string]string{}, Posts: map[string]string{}, Transforms: map[string]string{}, Inputs: map[string]string{}, Leaves: map[string]string{}}
	for i, c := range cs {
		args := make([]string, len(c.params))
		name := "args"
		if c.post || c.atom.Transform {
			name = "before"
		}
		for j := range c.params {
			args[j] = fmt.Sprintf("%s[%d]", name, j)
		}
		what := "the atom"
		if c.atom.Transform {
			what = "the next-state function"
		}
		where := strconv.Quote(fmt.Sprintf("%s%s %s", c.atom.at(), what, inprocess.Key(c.atom.Wire)))
		key := inprocess.Key(c.atom.Wire)
		call := fmt.Sprintf("csdfAtom%d(%s)", i, strings.Join(args, ", "))
		if c.atom.Transform {
			fn := fmt.Sprintf("CsdfTransform%d", i)
			out.Transforms[key] = fn
			w.printf("\n// %s is the next-state function %s.\nfunc %s(before []*value.Value) (out []map[string]*value.Value, err error) {\n\tdefer CatchAll(&err, %s)\n\treturn inprocess.Records(%s), nil\n}\n", fn, strconv.Quote(key), fn, where, call)
			continue
		}
		if !c.post {
			fn := fmt.Sprintf("CsdfGuard%d", i)
			out.Guards[key] = fn
			w.printf("\n// %s is the guard %s.\nfunc %s(args []*value.Value) (ok bool, err error) {\n\tdefer CatchAll(&err, %s)\n\treturn %s, nil\n}\n", fn, strconv.Quote(key), fn, where, call)
			leaves := fmt.Sprintf("CsdfLeaves%d", i)
			out.Leaves[key] = leaves
			w.printf("\n// %s is the leaves of the guard %s.\nfunc %s(args []*value.Value) (held bool, leaves []*bool, err error) {\n\tdefer CatchAll(&err, %s)\n\theld, leaves = csdfLeaves%d(%s)\n\treturn held, leaves, nil\n}\n", leaves, strconv.Quote(key), leaves, where, i, strings.Join(args, ", "))
			continue
		}
		places := "nil"
		if c.places != nil {
			ps := make([]string, len(c.places))
			for j, p := range c.places {
				ps[j] = strconv.Itoa(p)
			}
			places = "[]int{" + strings.Join(ps, ", ") + "}"
		}
		fn := fmt.Sprintf("CsdfPost%d", i)
		out.Posts[key] = fn
		w.printf("\n// %s is the post %s.\nfunc %s(before []*value.Value) (out [][]*value.Value, err error) {\n\tdefer CatchAll(&err, %s)\n\treturn inprocess.Allowed(%s, %t, %s), nil\n}\n", fn, strconv.Quote(key), fn, where, call, c.in, places)
	}
	for i, in := range inputs {
		args := make([]string, in.Inputs)
		for j := range args {
			args[j] = fmt.Sprintf("ins[%d]", j)
		}
		where := strconv.Quote(fmt.Sprintf("%sthe input function %s", in.at(), in.Function))
		fn := fmt.Sprintf("CsdfInputs%d", i)
		out.Inputs[in.Function] = fn
		w.printf("\n// %s is the input function %s.\nfunc %s(ins []*value.Value) (out [][]*value.Value, err error) {\n\tdefer CatchAll(&err, %s)\n\treturn inprocess.Valuations(csdfInput%d(%s)), nil\n}\n",
			fn, in.Function, fn, where, i, strings.Join(args, ", "))
	}
	w.printf("\n// CsdfAtoms are the atoms compiled, by their key.\nfunc CsdfAtoms() inprocess.Atoms {\n\tguards := map[string]inprocess.Guard{}\n\tposts := map[string]inprocess.Post{}\n\ttransforms := map[string]inprocess.Transform{}\n\tinputs := map[string]inprocess.Input{}\n")
	for _, name := range slices.Sorted(maps.Keys(out.Inputs)) {
		w.printf("\tinputs[%s] = %s\n", strconv.Quote(name), out.Inputs[name])
	}
	for _, key := range slices.Sorted(maps.Keys(out.Guards)) {
		w.printf("\tguards[%s] = %s\n", strconv.Quote(key), out.Guards[key])
	}
	for _, key := range slices.Sorted(maps.Keys(out.Posts)) {
		w.printf("\tposts[%s] = %s\n", strconv.Quote(key), out.Posts[key])
	}
	for _, key := range slices.Sorted(maps.Keys(out.Transforms)) {
		w.printf("\ttransforms[%s] = %s\n", strconv.Quote(key), out.Transforms[key])
	}
	w.printf("\treturn inprocess.Atoms{Guards: guards, Posts: posts, Transforms: transforms, Inputs: inputs}\n}\n")
	if _, err := format.Source(w.b.Bytes()); err != nil {
		return GeneratedAtoms{}, fmt.Errorf("compile.GenerateAtoms: internal error: %w", err)
	}
	out.Source = w.b.Bytes()
	return out, nil
}
