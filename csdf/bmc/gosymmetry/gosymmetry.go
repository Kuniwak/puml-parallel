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
	// counting give no ID whatever they are given.
	counting = []string{"Len", "Sum", "Abs", "Count", "Any", "All", "Eq", "Ne", "In", "Subset", "At", "Truthy",
		"IsNone", "IsBool", "IsInt", "IsFloat", "IsStr", "IsTuple", "IsSet", "IsMap", "IsInstance",
		"Int", "Bool", "Float", "Range", "Str", "len", "cap", "int", "int64", "float64", "bool"}
	// building give an ID when what they are given holds one.
	building = []string{"Tup", "SetOf", "Dict", "With", "Merge", "Without", "Union", "Intersect", "Minus", "Slice", "Iter",
		"Keys", "Items", "Add", "Sub", "Mul", "Div", "FloorDiv", "Mod", "Neg", "Where", "Listed", "append"}
	// mapping give what their closures give (Each, Cond, DictOf), and
	// binding call a closure of each element of their first argument.
	mapping = []string{"Each", "Cond", "DictOf"}
	binding = []string{"Any", "All", "Count", "Each", "Where", "Sorted", "DictOf"}
	// telling tell an ID by its spelling, code or hash: Text, a string
	// conversion, and any function of fmt, strconv or strings.
	telling        = []string{"Text", "string"}
	tellingPackage = []string{"fmt", "strconv", "strings"}
	// The methods of a value that tell an ID, give none, or give an ID
	// when the value holds one.
	tellingMethods  = []string{"Str", "String", "Hash", "Float64", "BigInt"}
	countingMethods = []string{"Len", "Kind", "Truth", "State", "Views"}
	buildingMethods = []string{"Elems", "Members", "Entries", "InOrder", "Get", "Fields", "Elem", "Set", "Without"}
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

// kind is what a name may hold: an ID (carry), or a map keyed by IDs.
type kind int

const (
	none kind = iota
	carry
	keyed
)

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
// of groups apart, the names params ranging over them and the maps keyed
// by them; found is false when it does not. As csdfbmc.formal.tells_apart
// reads Python:
//
//   - a string constant naming one ID does, a string literal or Str or
//     String of one, unless it is an argument of Tup, SetOf or Listed or an
//     element of a composite literal, as an element of a Python list, tuple
//     or set is, listing every ID of its group, as a domain does
//     (checks.Listed(Str("a"), Str("b")));
//   - so does ordering what may hold an ID, by Lt, Le, Gt, Ge or Cmp, by <,
//     <=, >, >=, or by Sort, Sorted, Min or Max; reading it with what tells
//     an ID by its spelling, code or hash (Text, a string conversion, the
//     methods Str, String, Hash, Float64 or BigInt, a function of fmt,
//     strconv or strings, + with a string constant); and giving it to a
//     function that is neither one of defs nor one of csdf/bmc/spec that
//     keeps the IDs.
//
// What may hold an ID is a name of params or maps, an identifier or a
// string key a binding is indexed by (b["x"]); an element or entry of what
// may; and what is built of them by csdf/bmc/spec. A value a map holds
// (Index(m, k), Values(m)) and a field read by its name (Field(r, "x"))
// do not, as a key is not itself ordered. A call of one of defs gives what
// may hold an ID when what it returns may, given which of its arguments
// may; its body is read by these rules, a recursion to a fixed point, and
// tells the IDs apart when it does. Len, Sum, Abs, Count, Any, All and the
// like give no ID.
func TellsApart(node ast.Node, params, maps map[string]bool, groups [][]string, defs Defs) (pos token.Pos, how string, found bool) {
	r := &reader{groups: groups, values: map[string]bool{}, defs: defs, summaries: map[string]summary{}, skip: map[ast.Node]bool{}, listed: map[ast.Node]bool{}}
	for _, g := range groups {
		for _, id := range g {
			r.values[id] = true
		}
	}
	env := map[string]kind{}
	for m := range maps {
		env[m] = keyed
	}
	for p := range params {
		env[p] = carry
	}
	r.list(node)
	return r.tells(node, env)
}

type summary struct {
	how     string
	returns bool
}

type reader struct {
	groups    [][]string
	values    map[string]bool
	defs      Defs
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

// carrier is the name through which e may hold an ID, or "".
func (r *reader) carrier(e ast.Expr, env map[string]kind) string {
	switch e := e.(type) {
	case *ast.Ident:
		if env[e.Name] != none {
			return e.Name
		}
	case *ast.IndexExpr:
		if name, ok := stringKey(e.Index); ok {
			if env[name] != none {
				return name
			}
			return ""
		}
		return r.carrier(e.X, env)
	case *ast.ParenExpr:
		return r.carrier(e.X, env)
	case *ast.StarExpr:
		return r.carrier(e.X, env)
	case *ast.UnaryExpr:
		if e.Op != token.NOT {
			return r.carrier(e.X, env)
		}
	case *ast.BinaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
			return r.first([]ast.Expr{e.X, e.Y}, env)
		}
	case *ast.CompositeLit:
		return r.first(e.Elts, env)
	case *ast.KeyValueExpr:
		return r.first([]ast.Expr{e.Key, e.Value}, env)
	case *ast.CallExpr:
		return r.callCarrier(e, env)
	}
	return ""
}

func (r *reader) first(es []ast.Expr, env map[string]kind) string {
	for _, e := range es {
		if n := r.carrier(e, env); n != "" {
			return n
		}
	}
	return ""
}

// bound is env with the parameters of the closure f bound: holding an ID
// when the elements of c, which the call calls it of, may.
func (r *reader) bound(f *ast.FuncLit, c ast.Expr, env map[string]kind) map[string]kind {
	if c == nil || r.carrier(c, env) == "" {
		return env
	}
	inner := maps(env)
	for _, field := range f.Type.Params.List {
		for _, n := range field.Names {
			inner[n.Name] = carry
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

func (r *reader) callCarrier(c *ast.CallExpr, env map[string]kind) string {
	name, pkg, recv := callee(c)
	if recv != nil {
		if slices.Contains(buildingMethods, name) {
			return r.first(append([]ast.Expr{recv}, c.Args...), env)
		}
		return ""
	}
	if name == "" || pkg == "" && env[name] != none {
		return ""
	}
	if fn, ok := r.defs[name]; ok && (pkg == "" || pkg == "defs") {
		if !r.summary(name, r.kinds(fn, c, env)).returns {
			return ""
		}
		if n := r.first(c.Args, env); n != "" {
			return n
		}
		return name
	}
	switch {
	case name == "Field" && len(c.Args) == 2:
		if _, ok := stringKey(c.Args[1]); ok {
			return ""
		}
		return r.carrier(c.Args[0], env)
	case (name == "Index" || name == "Lookup" || name == "Values") && len(c.Args) > 0:
		if r.isMap(c.Args[0], env) {
			return ""
		}
		return r.carrier(c.Args[0], env)
	case name == "Get" && len(c.Args) == 3:
		if r.isMap(c.Args[0], env) {
			return r.carrier(c.Args[2], env)
		}
		return r.first(c.Args, env)
	case slices.Contains(mapping, name):
		for _, a := range c.Args {
			if f, ok := a.(*ast.FuncLit); ok {
				inner := env
				if name != "Cond" {
					inner = r.bound(f, c.Args[0], env)
				}
				if r.returns(f.Body, inner) {
					return r.first(c.Args, env)
				}
			}
		}
		return ""
	case slices.Contains(building, name):
		return r.first(c.Args, env)
	case sorting[name] != "":
		return r.first(c.Args, env)
	}
	return ""
}

func (r *reader) isMap(e ast.Expr, env map[string]kind) bool {
	id, ok := e.(*ast.Ident)
	return ok && env[id.Name] == keyed
}

// returns is whether a return statement of body, not of a closure in it,
// gives what may hold an ID.
func (r *reader) returns(body *ast.BlockStmt, env map[string]kind) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if r.first(n.Results, env) != "" {
				found = true
			}
		}
		return !found
	})
	return found
}

// -- what tells the IDs apart -------------------------------------------------

func (r *reader) tells(node ast.Node, env map[string]kind) (pos token.Pos, how string, found bool) {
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

func (r *reader) how(node ast.Node, env map[string]kind) string {
	switch n := node.(type) {
	case *ast.BasicLit:
		if s, ok := stringConstant(n); ok && r.values[s] {
			return fmt.Sprintf("the constant %s names one symmetric ID", pythonRepr(s))
		}
	case *ast.BinaryExpr:
		switch n.Op {
		case token.LSS, token.LEQ, token.GTR, token.GEQ:
			if c := r.first([]ast.Expr{n.X, n.Y}, env); c != "" {
				return c + " is ordered"
			}
		case token.ADD:
			for _, p := range [][2]ast.Expr{{n.X, n.Y}, {n.Y, n.X}} {
				if lit, ok := p[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if c := r.carrier(p[1], env); c != "" {
						return told(c)
					}
				}
			}
		}
	case *ast.CallExpr:
		return r.callHow(n, env)
	}
	return ""
}

func (r *reader) callHow(c *ast.CallExpr, env map[string]kind) string {
	name, pkg, recv := callee(c)
	n := r.first(c.Args, env)
	if recv != nil {
		switch {
		case slices.Contains(tellingMethods, name):
			if rc := r.carrier(recv, env); rc != "" {
				return told(rc)
			}
			return ""
		case slices.Contains(countingMethods, name), slices.Contains(buildingMethods, name):
			return ""
		}
		if rc := r.carrier(recv, env); rc != "" {
			n = rc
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
	case pkg == "" && env[name] != none:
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
	case r.defs[name] != nil && (pkg == "" || pkg == "defs"):
		if s := r.summary(name, r.kinds(r.defs[name], c, env)); s.how != "" {
			return name + " tells the IDs apart: " + s.how
		}
		return ""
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

// kinds are what each parameter of fn may hold, given what the arguments
// of the call c may.
func (r *reader) kinds(fn *ast.FuncDecl, c *ast.CallExpr, env map[string]kind) []kind {
	var params []string
	for _, field := range fn.Type.Params.List {
		for _, n := range field.Names {
			params = append(params, n.Name)
		}
	}
	out := make([]kind, len(params))
	for i, a := range c.Args {
		k := none
		if r.isMap(a, env) {
			k = keyed
		} else if r.carrier(a, env) != "" {
			k = carry
		}
		if i >= len(params) || c.Ellipsis.IsValid() {
			if k != none {
				for j := range out {
					out[j] = carry
				}
				return out
			}
			continue
		}
		out[i] = k
	}
	return out
}

// summary is how the body of the definition name tells the IDs apart, and
// whether what it returns may hold an ID, its parameters holding what
// kinds says; a recursion is read to a fixed point, from a body that tells
// nothing apart and returns no ID.
func (r *reader) summary(name string, kinds []kind) summary {
	key := fmt.Sprint(name, kinds)
	if s, ok := r.summaries[key]; ok {
		return s
	}
	r.summaries[key] = summary{}
	r.order = append(r.order, key)
	known := len(r.order)
	fn := r.defs[name]
	for {
		env := map[string]kind{}
		i := 0
		for _, field := range fn.Type.Params.List {
			for _, n := range field.Names {
				if kinds[i] != none {
					env[n.Name] = kinds[i]
				}
				i++
			}
		}
		read := r.read(fn, env)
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

func (r *reader) read(fn *ast.FuncDecl, env map[string]kind) summary {
	r.list(fn)
	for grown := true; grown; {
		before := len(env)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				if r.first(n.Rhs, env) != "" {
					for _, l := range n.Lhs {
						if id, ok := l.(*ast.Ident); ok && id.Name != "_" {
							env[id.Name] = carry
						}
					}
				}
			case *ast.ValueSpec:
				if r.first(n.Values, env) != "" {
					for _, id := range n.Names {
						env[id.Name] = carry
					}
				}
			case *ast.RangeStmt:
				if r.carrier(n.X, env) != "" {
					for _, e := range []ast.Expr{n.Key, n.Value} {
						if id, ok := e.(*ast.Ident); ok && id.Name != "_" {
							env[id.Name] = carry
						}
					}
				}
			}
			return true
		})
		grown = len(env) != before
	}
	_, how, _ := r.tells(fn.Body, env)
	return summary{how: how, returns: r.returns(fn.Body, env)}
}

func maps(env map[string]kind) map[string]kind {
	out := make(map[string]kind, len(env))
	for k, v := range env {
		out[k] = v
	}
	return out
}

func told(name string) string {
	return name + " is read by what tells an ID by its spelling, code or hash"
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
