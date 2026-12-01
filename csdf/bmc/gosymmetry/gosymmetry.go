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
	"strings"
)

// The functions of csdf/bmc/spec and the Go builtins a reader knows, each
// read as the Python builtin it is (csdfbmc.formal):
var (
	// ordering order two values.
	ordering = []string{"Lt", "Le", "Gt", "Ge", "Cmp"}
	// sorting order the values of a collection, as the builtin named.
	sorting = map[string]string{"Sort": "sorted", "Sorted": "sorted", "Min": "min", "Max": "max"}
	// counting give no ID whatever they are given (Len refuses an ID
	// itself, whose length is its spelling's).
	counting = []string{"Len", "Sum", "Abs", "Count", "Any", "All", "Eq", "Ne", "In", "Subset", "At", "Truthy",
		"IsNone", "IsBool", "IsInt", "IsFloat", "IsStr", "IsTuple", "IsSet", "IsMap", "IsInstance",
		"Int", "Bool", "Float", "Range", "Str", "len", "cap", "int", "int64", "float64", "bool"}
	// building give a collection holding an ID when what they are given
	// holds one.
	building = []string{"Tup", "SetOf", "Dict", "With", "Merge", "Without", "Union", "Intersect", "Minus", "Slice", "Iter",
		"Keys", "Items", "Where", "Listed", "append", "Sort", "Sorted"}
	// arithmetic compute with numbers, as Python's operators do; Add and
	// Sub of collections, which concatenate or take a difference, keep
	// the IDs.
	arithmetic = []string{"Add", "Sub", "Mul", "Div", "FloorDiv", "Mod", "Neg"}
	collecting = []string{"Add", "Sub"}
	// mapping give what their closures give (Each, Cond, DictOf), and
	// binding call a closure of each element of their first argument,
	// which they iterate, as iterating does.
	mapping   = []string{"Each", "Cond", "DictOf"}
	binding   = []string{"Any", "All", "Count", "Each", "Where", "Sorted", "DictOf"}
	iterating = []string{"Any", "All", "Count", "Each", "Where", "Sorted", "DictOf", "Iter"}
	// telling tell an ID by its spelling, code or hash: Text, a string
	// conversion, and any function of fmt, strconv or strings.
	telling        = []string{"Text", "string"}
	tellingPackage = []string{"fmt", "strconv", "strings"}
	// The methods of a value that tell an ID, give none, or give an ID
	// when the value holds one: an element (Get, Elem) or a collection.
	tellingMethods  = []string{"Str", "String", "Hash", "Float64", "BigInt"}
	countingMethods = []string{"Len", "Kind", "Truth", "State", "Views"}
	elementMethods  = []string{"Get", "Elem"}
	buildingMethods = []string{"Elems", "Members", "Entries", "InOrder", "Fields", "Set", "Without"}
	// packages are the packages a definition or a checks module may call
	// a function of.
	packages = []string{"fmt", "strconv", "strings", "math", "sort", "slices", "maps", "unicode", "utf8", "bytes",
		"value", "spec", "defs", "checks", "glue"}
	// listing are the functions whose arguments are listed as the elements
	// of a Python list, tuple or set are, and constructing those that make
	// a string constant.
	listing      = []string{"Tup", "SetOf", "Listed"}
	constructing = []string{"Str", "String"}
)

// Kind is what a name may hold: an ID itself (Scalar), IDs inside a
// collection or a record (Carry), IDs as the keys of a map whose values
// hold none (Map), or IDs as its keys and in its values (Valued); None
// holds no ID.
type Kind int

const (
	None Kind = iota
	Scalar
	Carry
	Map
	Valued
)

// Holding is what may hold an ID: Kinds, of the names that may, and
// Fields, the fields that may, every field when nil.
type Holding struct {
	Kinds  map[string]Kind
	Fields map[string]bool
}

// Defs are the functions a reader follows a call into, by name: the
// definitions, and the functions of the checks module.
type Defs map[string]*ast.FuncDecl

// DefsOf are the functions files declare, but methods.
func DefsOf(files ...*ast.File) Defs {
	defs := Defs{}
	for _, f := range files {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
				defs[fn.Name.Name] = fn
			}
		}
	}
	return defs
}

// TellsApart is where and how the Go source node tells two IDs of a group
// of groups apart, h saying what may hold one; found is false when it
// does not. As csdfbmc.formal.tells_apart reads Python, what may hold an
// ID admits Eq, Ne, membership, use as a key, and being passed and built
// into a collection; anything else tells the IDs apart:
//
//   - a string constant naming one ID, a string literal or Str or String
//     of one, unless it is an argument of Tup, SetOf or Listed or an
//     element of a composite literal, as an element of a Python list,
//     tuple or set is, listing every ID of its group, as a domain does
//     (checks.Listed(Str("a"), Str("b")));
//   - ordering what may hold an ID, by Lt, Le, Gt, Ge or Cmp, by <, <=, >,
//     >=, or by Sort, Sorted, Min or Max;
//   - computing with it (Mul, Div, FloorDiv, Mod, Neg, Go's operators, and
//     Add and Sub of an ID itself);
//   - reading it by its spelling, code or hash: Text, a string
//     conversion, the methods Str, String, Hash, Float64 or BigInt, a
//     function of fmt, strconv or strings; Len of, In, indexing or
//     iterating an ID itself;
//   - giving it to a function that is neither one of defs nor one of
//     csdf/bmc/spec that keeps the IDs.
//
// What may hold an ID is a name of h, an identifier or a string key a
// binding is indexed by (b["x"]); an element of what may; a field of what
// may that h names (Field(r, "x")); a value of a Valued map (Index(m, k),
// Values(m)); and what csdf/bmc/spec builds of them. A call of one of defs
// gives what may hold an ID when what it returns may, given what its
// arguments may hold; its body is read by these rules, a recursion to a
// fixed point.
func TellsApart(node ast.Node, h Holding, groups [][]string, defs Defs) (pos token.Pos, how string, found bool) {
	r := newReader(groups, defs, h.Fields)
	env := map[string]Kind{}
	for n, k := range h.Kinds {
		if k != None {
			env[n] = k
		}
	}
	r.list(node)
	return r.tells(node, env)
}

// FuncTellsApart is how the function fn, a *ast.FuncLit or a
// *ast.FuncDecl, tells two IDs of a group of groups apart, its arguments
// holding what kinds says in order, read by the rules of TellsApart; ""
// when it does not. A variadic parameter is its arguments, args[i] holding
// what the i-th of them may.
func FuncTellsApart(fn ast.Node, kinds []Kind, fields map[string]bool, groups [][]string, defs Defs) string {
	r := newReader(groups, defs, fields)
	return r.summaryOf(fn, kinds).how
}

func newReader(groups [][]string, defs Defs, fields map[string]bool) *reader {
	r := &reader{groups: groups, values: map[string]bool{}, defs: defs, fields: fields, summaries: map[string]summary{},
		skip: map[ast.Node]bool{}, listed: map[ast.Node]bool{}}
	for _, g := range groups {
		for _, id := range g {
			r.values[id] = true
		}
	}
	return r
}

type summary struct {
	how     string
	returns Kind
}

type reader struct {
	groups    [][]string
	values    map[string]bool
	defs      Defs
	fields    map[string]bool
	summaries map[string]summary
	order     []string
	skip      map[ast.Node]bool
	listed    map[ast.Node]bool
}

// list skips the constants of a literal listing every ID of a group.
func (r *reader) list(node ast.Node) {
	if r.listed[node] {
		return
	}
	r.listed[node] = true
	ast.Inspect(node, func(n ast.Node) bool {
		var elems []ast.Expr
		switch n := n.(type) {
		case *ast.CallExpr:
			if !slices.Contains(listing, funcName(n.Fun)) {
				return true
			}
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
		for _, g := range r.groups {
			if !slices.ContainsFunc(g, func(id string) bool { return !listed[id] }) {
				for _, e := range elems {
					r.skip[e] = true
				}
			}
		}
		return true
	})
}

// -- what may hold an ID ------------------------------------------------------

// held is a name through which a value may hold an ID, and what it holds.
type held struct {
	name string
	kind Kind
}

func (h held) ok() bool { return h.kind != None }

func join(hs ...held) held {
	out := held{}
	for _, h := range hs {
		if !h.ok() {
			continue
		}
		if !out.ok() {
			out = held{h.name, Carry}
		}
		if h.kind == Scalar {
			out.kind = Scalar
		}
	}
	return out
}

// carrier is the name through which e may hold an ID, and what it holds.
func (r *reader) carrier(e ast.Expr, env map[string]Kind) held {
	switch e := e.(type) {
	case *ast.Ident:
		return held{e.Name, env[e.Name]}
	case *ast.IndexExpr:
		if name, ok := stringKey(e.Index); ok {
			return held{name, env[name]}
		}
		if x, ok := e.X.(*ast.Ident); ok {
			if lit, ok := e.Index.(*ast.BasicLit); ok && lit.Kind == token.INT {
				if k, ok := env[x.Name+"["+lit.Value+"]"]; ok {
					return held{x.Name, k}
				}
			}
		}
		return element(r.carrier(e.X, env))
	case *ast.ParenExpr:
		return r.carrier(e.X, env)
	case *ast.StarExpr:
		return r.carrier(e.X, env)
	case *ast.UnaryExpr:
		if e.Op != token.NOT {
			return r.carrier(e.X, env)
		}
	case *ast.BinaryExpr:
		if isArithmetic(e.Op) {
			return join(r.carrier(e.X, env), r.carrier(e.Y, env))
		}
	case *ast.CompositeLit:
		return r.collection(e.Elts, env)
	case *ast.KeyValueExpr:
		return join(r.carrier(e.Key, env), r.carrier(e.Value, env))
	case *ast.CallExpr:
		return r.callCarrier(e, env)
	}
	return held{}
}

// element is what an element or a value of what base holds may hold.
func element(base held) held {
	if !base.ok() || base.kind == Map {
		return held{}
	}
	return held{base.name, Scalar}
}

func (r *reader) field(base held, name string) held {
	if !base.ok() || r.fields != nil && !r.fields[name] {
		return held{}
	}
	return held{base.name, Scalar}
}

func (r *reader) collection(es []ast.Expr, env map[string]Kind) held {
	n := r.first(es, env)
	if n == "" {
		return held{}
	}
	return held{n, Carry}
}

func (r *reader) first(es []ast.Expr, env map[string]Kind) string {
	for _, e := range es {
		if h := r.carrier(e, env); h.ok() {
			return h.name
		}
	}
	return ""
}

func (r *reader) scalar(e ast.Expr, env map[string]Kind) string {
	if h := r.carrier(e, env); h.kind == Scalar {
		return h.name
	}
	return ""
}

// bound is env with the parameters of the closure f bound: each an ID
// when the collection c, whose elements the call calls it of, may hold
// one.
func (r *reader) bound(f *ast.FuncLit, c ast.Expr, env map[string]Kind) map[string]Kind {
	if c == nil || !r.carrier(c, env).ok() {
		return env
	}
	inner := clone(env)
	for _, field := range f.Type.Params.List {
		for _, n := range field.Names {
			inner[n.Name] = Scalar
		}
	}
	return inner
}

// callee is the function c calls and its receiver: a function named by an
// identifier or a package's (fmt.Sprint), with no receiver, or a method.
func callee(c *ast.CallExpr) (name, pkg string, recv ast.Expr) {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name, "", nil
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && slices.Contains(packages, x.Name) {
			return f.Sel.Name, x.Name, nil
		}
		return f.Sel.Name, "", f.X
	}
	return "", "", nil
}

func (r *reader) callCarrier(c *ast.CallExpr, env map[string]Kind) held {
	name, pkg, recv := callee(c)
	if recv != nil {
		base := r.carrier(recv, env)
		if !base.ok() {
			base = held{r.first(c.Args, env), Carry}
			if base.name == "" {
				return held{}
			}
		}
		switch {
		case slices.Contains(elementMethods, name):
			return element(base)
		case slices.Contains(buildingMethods, name):
			return held{base.name, Carry}
		}
		return held{}
	}
	if name == "" || pkg == "" && env[name] != None {
		return held{}
	}
	if fn, ok := r.defs[name]; ok && (pkg == "" || pkg == "defs") {
		k := r.summaryOf(fn, r.kinds(fn, c, env)).returns
		if k == None {
			return held{}
		}
		if n := r.first(c.Args, env); n != "" {
			return held{n, k}
		}
		return held{name, k}
	}
	switch {
	case name == "Field" && len(c.Args) == 2:
		if s, ok := stringKey(c.Args[1]); ok {
			return r.field(r.carrier(c.Args[0], env), s)
		}
		return element(r.carrier(c.Args[0], env))
	case (name == "Index" || name == "Lookup") && len(c.Args) > 0:
		return element(r.carrier(c.Args[0], env))
	case name == "Get" && len(c.Args) == 3:
		return join(element(r.carrier(c.Args[0], env)), r.carrier(c.Args[2], env))
	case name == "Values" && len(c.Args) == 1:
		if base := r.carrier(c.Args[0], env); base.ok() && base.kind != Map {
			return held{base.name, Carry}
		}
		return held{}
	case slices.Contains(mapping, name):
		for _, a := range c.Args {
			if f, ok := a.(*ast.FuncLit); ok {
				inner := env
				if name != "Cond" {
					inner = r.bound(f, c.Args[0], env)
				}
				if k := r.returns(f.Body, inner); k != None {
					if name == "Cond" {
						return held{r.first(c.Args, env), k}
					}
					return held{r.first(c.Args, env), Carry}
				}
			}
		}
		return held{}
	case slices.Contains(building, name):
		return r.collection(c.Args, env)
	case slices.Contains(arithmetic, name):
		hs := make([]held, len(c.Args))
		for i, a := range c.Args {
			hs[i] = r.carrier(a, env)
		}
		return join(hs...)
	case name == "Min" || name == "Max":
		if n := r.first(c.Args, env); n != "" {
			return held{n, Scalar}
		}
	}
	return held{}
}

// returns is what a return statement of body, not of a closure in it,
// gives may hold.
func (r *reader) returns(body *ast.BlockStmt, env map[string]Kind) Kind {
	var hs []held
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			for _, e := range n.Results {
				hs = append(hs, r.carrier(e, env))
			}
		}
		return true
	})
	return join(hs...).kind
}

// -- what tells the IDs apart -------------------------------------------------

func (r *reader) tells(node ast.Node, env map[string]Kind) (pos token.Pos, how string, found bool) {
	if node == nil || r.skip[node] {
		return 0, "", false
	}
	if how := r.how(node, env); how != "" {
		return node.Pos(), how, true
	}
	if c, ok := node.(*ast.CallExpr); ok {
		name, _, recv := callee(c)
		if recv == nil && slices.Contains(binding, name) {
			if pos, how, found := r.tells(c.Fun, env); found {
				return pos, how, found
			}
			for _, a := range c.Args {
				inner := env
				if f, ok := a.(*ast.FuncLit); ok {
					inner = r.bound(f, c.Args[0], env)
				}
				if pos, how, found := r.tells(a, inner); found {
					return pos, how, found
				}
			}
			return 0, "", false
		}
	}
	ast.Inspect(node, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		if n == node {
			return true
		}
		pos, how, found = r.tells(n, env)
		return false
	})
	return pos, how, found
}

// variadicArg says whether e reads an argument of a variadic parameter,
// args[i], which env holds by itself.
func variadicArg(e *ast.IndexExpr, env map[string]Kind) bool {
	x, ok := e.X.(*ast.Ident)
	lit, isInt := e.Index.(*ast.BasicLit)
	if !ok || !isInt || lit.Kind != token.INT {
		return false
	}
	_, held := env[x.Name+"["+lit.Value+"]"]
	return held
}

func isArithmetic(op token.Token) bool {
	switch op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR, token.SHL, token.SHR, token.AND_NOT:
		return true
	}
	return false
}

func (r *reader) how(node ast.Node, env map[string]Kind) string {
	switch n := node.(type) {
	case *ast.BasicLit:
		if s, ok := stringConstant(n); ok && r.values[s] {
			return fmt.Sprintf("the constant %s names one symmetric ID", pythonRepr(s))
		}
	case *ast.BinaryExpr:
		switch {
		case n.Op == token.LSS || n.Op == token.LEQ || n.Op == token.GTR || n.Op == token.GEQ:
			if c := r.first([]ast.Expr{n.X, n.Y}, env); c != "" {
				return c + " is ordered"
			}
		case isArithmetic(n.Op):
			if c := r.first([]ast.Expr{n.X, n.Y}, env); c != "" {
				return computed(c)
			}
		}
	case *ast.UnaryExpr:
		if n.Op != token.NOT {
			if c := r.carrier(n.X, env); c.ok() {
				return computed(c.name)
			}
		}
	case *ast.IndexExpr:
		if _, ok := stringKey(n.Index); !ok && !variadicArg(n, env) {
			if s := r.scalar(n.X, env); s != "" {
				return told(s)
			}
		}
	case *ast.RangeStmt:
		if s := r.scalar(n.X, env); s != "" {
			return told(s)
		}
	case *ast.CallExpr:
		return r.callHow(n, env)
	}
	return ""
}

func (r *reader) callHow(c *ast.CallExpr, env map[string]Kind) string {
	name, pkg, recv := callee(c)
	n := r.first(c.Args, env)
	if recv != nil {
		switch {
		case slices.Contains(tellingMethods, name):
			if rc := r.carrier(recv, env); rc.ok() {
				return told(rc.name)
			}
			return ""
		case slices.Contains(countingMethods, name), slices.Contains(buildingMethods, name), slices.Contains(elementMethods, name):
			return ""
		}
		if rc := r.carrier(recv, env); rc.ok() {
			n = rc.name
		}
		if n == "" {
			return ""
		}
		return unread(n, name)
	}
	if name == "" {
		if n == "" {
			return ""
		}
		return unread(n, "a function")
	}
	switch {
	case pkg == "" && env[name] != None:
	case slices.Contains(ordering, name):
		if n != "" {
			return n + " is ordered"
		}
		return ""
	case sorting[name] != "":
		if n != "" {
			return sorting[name] + " orders " + n
		}
		return ""
	case slices.Contains(telling, name) || slices.Contains(tellingPackage, pkg):
		if n != "" {
			return told(n)
		}
		return ""
	case slices.Contains(arithmetic, name):
		hs := make([]held, len(c.Args))
		for i, a := range c.Args {
			hs[i] = r.carrier(a, env)
		}
		if j := join(hs...); j.ok() && (!slices.Contains(collecting, name) || j.kind == Scalar) {
			return computed(j.name)
		}
		return ""
	case name == "Len" && len(c.Args) == 1:
		if s := r.scalar(c.Args[0], env); s != "" {
			return told(s)
		}
		return ""
	case name == "In" && len(c.Args) == 2:
		if s := r.scalar(c.Args[1], env); s != "" {
			return told(s)
		}
		return ""
	case r.defs[name] != nil && (pkg == "" || pkg == "defs"):
		if s := r.summaryOf(r.defs[name], r.kinds(r.defs[name], c, env)); s.how != "" {
			return name + " tells the IDs apart: " + s.how
		}
		return ""
	}
	if slices.Contains(iterating, name) && len(c.Args) > 0 {
		if s := r.scalar(c.Args[0], env); s != "" {
			return told(s)
		}
	}
	switch {
	case pkg == "" && env[name] != None:
	case slices.Contains(counting, name), slices.Contains(building, name), slices.Contains(mapping, name),
		name == "Field", name == "Index", name == "Lookup", name == "Values", name == "Get":
		return ""
	}
	if n == "" {
		return ""
	}
	return unread(n, name)
}

// -- the definitions -------------------------------------------------------------

// kinds are what each argument of the call c of fn may hold.
func (r *reader) kinds(fn *ast.FuncDecl, c *ast.CallExpr, env map[string]Kind) []Kind {
	out := make([]Kind, len(c.Args))
	for i, a := range c.Args {
		out[i] = r.carrier(a, env).kind
	}
	if c.Ellipsis.IsValid() && slices.ContainsFunc(out, func(k Kind) bool { return k != None }) {
		for i := range out {
			out[i] = Scalar
		}
	}
	return out
}

// funcParts are the parameters and the body of fn, a *ast.FuncDecl or a
// *ast.FuncLit, and the name of its variadic parameter, if any.
func funcParts(fn ast.Node) (params []string, variadic string, body *ast.BlockStmt) {
	var t *ast.FuncType
	switch fn := fn.(type) {
	case *ast.FuncDecl:
		t, body = fn.Type, fn.Body
	case *ast.FuncLit:
		t, body = fn.Type, fn.Body
	default:
		return nil, "", nil
	}
	for _, field := range t.Params.List {
		_, isVariadic := field.Type.(*ast.Ellipsis)
		for _, n := range field.Names {
			if isVariadic {
				variadic = n.Name
			} else {
				params = append(params, n.Name)
			}
		}
	}
	return params, variadic, body
}

// summaryOf is how the body of fn tells the IDs apart, and what what it
// returns may hold, its arguments holding what kinds says; a recursion is
// read to a fixed point, from a body that tells nothing apart and returns
// no ID.
func (r *reader) summaryOf(fn ast.Node, kinds []Kind) summary {
	key := fmt.Sprintf("%p%v", fn, kinds)
	if s, ok := r.summaries[key]; ok {
		return s
	}
	r.summaries[key] = summary{}
	r.order = append(r.order, key)
	known := len(r.order)
	params, variadic, body := funcParts(fn)
	if body == nil {
		return summary{}
	}
	for {
		env := map[string]Kind{}
		for i, k := range kinds {
			switch {
			case i < len(params):
				if k != None {
					env[params[i]] = k
				}
			case variadic != "":
				env[fmt.Sprintf("%s[%d]", variadic, i-len(params))] = k
				env[variadic] = join(held{variadic, env[variadic]}, held{variadic, k}).kind
			default:
				if k != None {
					for _, p := range params {
						env[p] = Scalar
					}
				}
			}
		}
		if variadic != "" && env[variadic] == None {
			delete(env, variadic)
		}
		read := r.read(fn, body, env)
		if read == r.summaries[key] {
			return read
		}
		r.summaries[key] = read
		// What was read since assumed what key gave before.
		for _, later := range r.order[known:] {
			delete(r.summaries, later)
		}
		r.order = r.order[:known]
	}
}

func (r *reader) read(fn ast.Node, body *ast.BlockStmt, env map[string]Kind) summary {
	r.list(fn)
	set := func(id *ast.Ident, k Kind) {
		if id.Name != "_" && k != None && env[id.Name] != Scalar {
			env[id.Name] = k
		}
	}
	for grown := true; grown; {
		before := clone(env)
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				k := Kind(None)
				for _, e := range n.Rhs {
					k = join(held{"", k}, r.carrier(e, env)).kind
				}
				for _, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						set(id, k)
					}
				}
			case *ast.ValueSpec:
				k := Kind(None)
				for _, e := range n.Values {
					k = join(held{"", k}, r.carrier(e, env)).kind
				}
				for _, id := range n.Names {
					set(id, k)
				}
			case *ast.RangeStmt:
				if r.carrier(n.X, env).ok() {
					for _, e := range []ast.Expr{n.Key, n.Value} {
						if id, ok := e.(*ast.Ident); ok {
							set(id, Scalar)
						}
					}
				}
			}
			return true
		})
		grown = !equal(before, env)
	}
	_, how, _ := r.tells(body, env)
	return summary{how: how, returns: r.returns(body, env)}
}

func clone(env map[string]Kind) map[string]Kind {
	out := make(map[string]Kind, len(env))
	for k, v := range env {
		out[k] = v
	}
	return out
}

func equal(a, b map[string]Kind) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func told(name string) string {
	return name + " is read by what tells an ID by its spelling, code or hash"
}

func computed(name string) string {
	return name + " is computed with, as a number is"
}

func unread(name, fn string) string {
	return name + " is given to " + fn + ", which is neither a definition nor a builtin that keeps the IDs"
}

// stringKey is the string the key e is a constant of: a string literal.
func stringKey(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// stringConstant is the string e is a constant of: a string literal, or a
// call of one argument that is one (Str("a")).
func stringConstant(e ast.Expr) (string, bool) {
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 && slices.Contains(constructing, funcName(c.Fun)) {
		e = c.Args[0]
	}
	return stringKey(e)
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

// pythonRepr is s as Python's repr writes a string of no quote or
// backslash, and quoted as Go quotes it otherwise.
func pythonRepr(s string) string {
	if strings.ContainsAny(s, "'\\") || !strconv.CanBackquote(s) {
		return strconv.Quote(s)
	}
	return "'" + s + "'"
}
