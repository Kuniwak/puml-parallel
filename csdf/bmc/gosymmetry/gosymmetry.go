// Package gosymmetry reads Go source as csdfbmc.formal.tells_apart reads
// Python: whether it tells apart two IDs of a group that symmetry
// reduction would rename (docs/glues/go.md, SYMMETRIC).
package gosymmetry

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"maps"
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
		"Int", "Bool", "Float", "Range", "Str", "at", "len", "cap", "int", "int64", "float64", "bool"}
	// building give a collection of what they are given holds; keeping
	// those of them that give the elements of their first argument.
	building = []string{"Tup", "SetOf", "Dict", "With", "Merge", "Without", "Union", "Intersect", "Minus", "Slice", "Iter",
		"Keys", "Items", "Where", "Listed", "append", "Sort", "Sorted"}
	keeping = []string{"Iter", "Where", "Slice", "Sort", "Sorted", "Union", "Intersect", "Minus"}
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
		"value", "spec", "defs", "checks", "protocol"}
	// listing are the functions whose arguments are listed as the elements
	// of a Python list, tuple or set are, and constructing those that make
	// a string constant.
	listing      = []string{"Tup", "SetOf", "Listed"}
	constructing = []string{"Str", "String"}
)

// Kind is what a name may hold, as csdfbmc.formal says: an ID itself
// (Scalar); IDs inside a collection or a record, whose element may be one
// (Carry); records holding IDs, whose element is a record (Records); IDs
// as the keys of a map whose values hold none (Map), whose values may be
// an ID (Valued), or whose values are records holding IDs (RecordValued);
// None holds no ID.
type Kind int

const (
	None Kind = iota
	Scalar
	Carry
	Map
	Valued
	Records
	RecordValued
	// The items of a map keyed by IDs whose values hold none, may be an
	// ID, or are records holding IDs: a collection of pairs; and such a
	// pair, an ID and a value of the map.
	ItemsOfMap
	ItemsOfValued
	ItemsOfRecordValued
	PairOfMap
	PairOfValued
	PairOfRecordValued
)

// items, pair and second are the items of a map of a kind, a pair of
// them, and what the value of a pair holds.
var (
	items  = map[Kind]Kind{Map: ItemsOfMap, Valued: ItemsOfValued, RecordValued: ItemsOfRecordValued}
	second = map[Kind]Kind{PairOfMap: None, PairOfValued: Scalar, PairOfRecordValued: Carry}
)

func (k Kind) isMap() bool { return k == Map || k == Valued || k == RecordValued }

// element, value and values are what an element, a value and the values
// of what holds a kind hold.
var (
	element = map[Kind]Kind{Scalar: Scalar, Carry: Scalar, Records: Carry, Map: Scalar, Valued: Scalar, RecordValued: Scalar,
		ItemsOfMap: PairOfMap, ItemsOfValued: PairOfValued, ItemsOfRecordValued: PairOfRecordValued,
		PairOfMap: Scalar, PairOfValued: Scalar, PairOfRecordValued: Scalar}
	value = map[Kind]Kind{Scalar: Scalar, Carry: Scalar, Records: Carry, Map: None, Valued: Scalar, RecordValued: Carry,
		ItemsOfMap: PairOfMap, ItemsOfValued: PairOfValued, ItemsOfRecordValued: PairOfRecordValued,
		PairOfMap: Scalar, PairOfValued: Scalar, PairOfRecordValued: Scalar}
	values = map[Kind]Kind{Scalar: Carry, Carry: Carry, Records: Records, Map: None, Valued: Carry, RecordValued: Records,
		ItemsOfMap: Carry, ItemsOfValued: Carry, ItemsOfRecordValued: Carry, PairOfMap: Carry, PairOfValued: Carry, PairOfRecordValued: Carry}
)

// at is what the i-th of what h holds holds: of a pair of a map, its key
// or its value.
func at(h held, i int64, what string) held {
	if k, ok := second[h.kind]; ok {
		switch i {
		case 0:
			k = Scalar
		case 1:
		default:
			k = None
		}
		if k == None {
			return held{}
		}
		return held{h.name, k, what + ", where " + h.why}
	}
	return derived(h, value, what)
}

// intConstant is the integer e is a constant of: an integer literal, or
// Int of one.
func intConstant(e ast.Expr) (int64, bool) {
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 && funcName(c.Fun) == "Int" {
		e = c.Args[0]
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	i, err := strconv.ParseInt(lit.Value, 0, 64)
	return i, err == nil
}

// Holding is what may hold an ID: Kinds, of the names that may, and why
// each may, by name; Fields, the fields that may, every field when nil;
// and ScalarFields, those of them that may be an ID itself, every field
// of Fields when nil.
type Holding struct {
	Kinds        map[string]Kind
	Why          map[string]string
	Fields       map[string]bool
	ScalarFields map[string]bool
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
//   - reading an ID itself by its spelling, code or hash: Text, a string
//     conversion, the methods Str, String, Hash, Float64 or BigInt, a
//     function of fmt, strconv or strings; Len of, In, indexing or
//     iterating it;
//   - giving what may hold one to a function that is neither one of defs
//     nor one of csdf/bmc/spec that keeps the IDs.
//
// What may hold an ID is a name of h, an identifier or a string key a
// binding is indexed by (b["x"]); an element or a value of what may, as
// its kind says; a field of what may that h names (Field(r, "x")); and
// what csdf/bmc/spec builds of them. A call of one of defs gives what may
// hold an ID when what it returns may, given what its arguments may hold;
// its body is read by these rules, a recursion to a fixed point. how names
// the expression that tells the IDs apart and why what it reads may hold
// one.
func TellsApart(node ast.Node, h Holding, groups [][]string, defs Defs) (pos token.Pos, how string, found bool) {
	r := newReader(groups, defs, h.Fields, h.ScalarFields)
	env := map[string]held{}
	for n, k := range h.Kinds {
		if k != None {
			why := h.Why[n]
			if why == "" {
				why = n + " may hold an ID"
			}
			env[n] = held{n, k, why}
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
func FuncTellsApart(fn ast.Node, kinds []Kind, fields, scalarFields map[string]bool, groups [][]string, defs Defs) string {
	r := newReader(groups, defs, fields, scalarFields)
	return r.summaryOf(fn, kinds).how
}

func newReader(groups [][]string, defs Defs, fields, scalarFields map[string]bool) *reader {
	r := &reader{groups: groups, values: map[string]bool{}, defs: defs, fields: fields, scalarFields: scalarFields,
		summaries: map[string]summary{}, skip: map[ast.Node]bool{}, listed: map[ast.Node]bool{}}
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
	groups       [][]string
	values       map[string]bool
	defs         Defs
	fields       map[string]bool
	scalarFields map[string]bool
	summaries    map[string]summary
	order        []string
	skip         map[ast.Node]bool
	listed       map[ast.Node]bool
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

// held is a name through which a value may hold an ID, what it holds, and
// why it may hold one.
type held struct {
	name string
	kind Kind
	why  string
}

func (h held) ok() bool { return h.kind != None }

// derived is what the part of h table names holds, what saying what it is.
func derived(h held, table map[Kind]Kind, what string) held {
	if !h.ok() || table[h.kind] == None {
		return held{}
	}
	return held{h.name, table[h.kind], what + ", where " + h.why}
}

// join is what holds an ID of hs: a map keyed by IDs when every one of
// them is one (its values the most any of theirs may hold), else the most
// an ID itself any of them is. Keep in step with _join of
// csdfbmc/formal.py.
func join(hs ...held) held {
	var ok []held
	for _, h := range hs {
		if h.ok() {
			ok = append(ok, h)
		}
	}
	if len(ok) == 0 {
		return held{}
	}
	if _, pair := second[ok[0].kind]; (pair || ok[0].kind >= ItemsOfMap) && !slices.ContainsFunc(ok, func(h held) bool { return h.kind != ok[0].kind }) {
		return ok[0]
	}
	if !slices.ContainsFunc(ok, func(h held) bool { return !h.kind.isMap() }) {
		for _, k := range []Kind{Valued, RecordValued, Map} {
			if i := slices.IndexFunc(ok, func(h held) bool { return h.kind == k }); i >= 0 {
				return ok[i]
			}
		}
	}
	for _, k := range []Kind{Scalar, Carry, Map, Valued, RecordValued, Records} {
		if i := slices.IndexFunc(ok, func(h held) bool { return h.kind == k }); i >= 0 {
			out := ok[i]
			if out.kind.isMap() {
				out.kind = Carry
			}
			return out
		}
	}
	return ok[0]
}

// text is e as Go writes it.
func text(e ast.Node) string {
	var b bytes.Buffer
	if err := printer.Fprint(&b, token.NewFileSet(), e); err != nil {
		return fmt.Sprintf("%T", e)
	}
	return b.String()
}

// carrier is what e may hold an ID through.
func (r *reader) carrier(e ast.Expr, env map[string]held) held {
	switch e := e.(type) {
	case *ast.Ident:
		return env[e.Name]
	case *ast.IndexExpr:
		if name, ok := stringKey(e.Index); ok {
			return env[name]
		}
		if x, ok := e.X.(*ast.Ident); ok {
			if lit, ok := e.Index.(*ast.BasicLit); ok && lit.Kind == token.INT {
				if h, ok := env[x.Name+"["+lit.Value+"]"]; ok {
					return h
				}
			}
		}
		return derived(r.carrier(e.X, env), value, text(e)+" is a value of "+text(e.X))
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

func (r *reader) field(base held, name string) held {
	if !base.ok() || base.kind.isMap() || r.fields != nil && !r.fields[name] {
		return held{}
	}
	said := " (TYPES)"
	if r.fields == nil {
		said = ", as nothing says which fields hold none"
	}
	if r.scalarFields == nil || r.scalarFields[name] {
		return held{base.name, Scalar, base.why + ", and its field " + name + " may be an ID" + said}
	}
	return held{base.name, Carry, base.why + ", and its field " + name + " may hold an ID" + said}
}

func (r *reader) collection(es []ast.Expr, env map[string]held) held {
	hs := make([]held, len(es))
	for i, e := range es {
		hs[i] = r.carrier(e, env)
	}
	h := join(hs...)
	if !h.ok() {
		return held{}
	}
	if h.kind == Scalar {
		h.kind = Carry
	} else {
		h.kind = Records
	}
	return h
}

func (r *reader) first(es []ast.Expr, env map[string]held) held {
	for _, e := range es {
		if h := r.carrier(e, env); h.ok() {
			return h
		}
	}
	return held{}
}

func (r *reader) scalar(e ast.Expr, env map[string]held) held {
	if h := r.carrier(e, env); h.kind == Scalar {
		return h
	}
	return held{}
}

// bound is env with the parameters of the closure f bound: each holding
// what an element of the collection c, whose elements the call calls it
// of, may.
func (r *reader) bound(f *ast.FuncLit, c ast.Expr, env map[string]held) map[string]held {
	if c == nil {
		return env
	}
	h := r.carrier(c, env)
	if !h.ok() {
		return env
	}
	inner := clone(env)
	for _, field := range f.Type.Params.List {
		for _, n := range field.Names {
			inner[n.Name] = held{n.Name, element[h.kind], n.Name + " is an element of " + text(c) + ", where " + h.why}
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

func (r *reader) callCarrier(c *ast.CallExpr, env map[string]held) held {
	name, pkg, recv := callee(c)
	if recv != nil {
		base := r.carrier(recv, env)
		if !base.ok() {
			return r.collection(c.Args, env)
		}
		switch {
		case slices.Contains(elementMethods, name):
			return derived(base, value, text(c)+" is a value of "+text(recv))
		case slices.Contains(buildingMethods, name):
			return held{base.name, values[base.kind], base.why}
		}
		return held{}
	}
	if name == "" || pkg == "" && env[name].ok() {
		return held{}
	}
	if fn, ok := r.defs[name]; ok && (pkg == "" || pkg == "defs") {
		k := r.summaryOf(fn, r.kinds(c, env)).returns
		if k == None {
			return held{}
		}
		n := r.first(c.Args, env).name
		if n == "" {
			n = name
		}
		return held{n, k, name + " returns what may hold an ID"}
	}
	switch {
	case name == "Field" && len(c.Args) == 2:
		if s, ok := stringKey(c.Args[1]); ok {
			return r.field(r.carrier(c.Args[0], env), s)
		}
		return derived(r.carrier(c.Args[0], env), value, text(c)+" is a value of "+text(c.Args[0]))
	case (name == "Index" || name == "Lookup") && len(c.Args) > 0:
		if len(c.Args) == 2 {
			if i, ok := intConstant(c.Args[1]); ok {
				return at(r.carrier(c.Args[0], env), i, text(c)+" is a part of "+text(c.Args[0]))
			}
		}
		return derived(r.carrier(c.Args[0], env), value, text(c)+" is a value of "+text(c.Args[0]))
	case name == "Get" && len(c.Args) == 3:
		if s, ok := stringKey(c.Args[1]); ok {
			return join(r.field(r.carrier(c.Args[0], env), s), r.carrier(c.Args[2], env))
		}
		if s, ok := stringConstant(c.Args[1]); ok {
			return join(r.field(r.carrier(c.Args[0], env), s), r.carrier(c.Args[2], env))
		}
		return join(derived(r.carrier(c.Args[0], env), value, text(c)+" is a value of "+text(c.Args[0])), r.carrier(c.Args[2], env))
	case name == "Values" && len(c.Args) == 1:
		return derived(r.carrier(c.Args[0], env), values, text(c)+" are the values of "+text(c.Args[0]))
	case name == "Items" && len(c.Args) == 1 && items[r.carrier(c.Args[0], env).kind] != None:
		h := r.carrier(c.Args[0], env)
		return held{h.name, items[h.kind], text(c) + " are the items of " + text(c.Args[0]) + ", where " + h.why}
	case (name == "Keys" || name == "Items") && len(c.Args) == 1:
		if h := r.carrier(c.Args[0], env); h.ok() {
			return held{h.name, Carry, h.why}
		}
		return held{}
	case name == "Cond":
		var hs []held
		for _, a := range c.Args {
			if f, ok := a.(*ast.FuncLit); ok {
				hs = append(hs, r.returned(f.Body, env))
			}
		}
		h := join(hs...)
		if h.ok() && h.name == "" {
			h.name = text(c)
		}
		return h
	case slices.Contains(mapping, name):
		for _, a := range c.Args {
			if f, ok := a.(*ast.FuncLit); ok {
				inner := env
				if name != "Cond" {
					inner = r.bound(f, c.Args[0], env)
				}
				if k := r.returns(f.Body, inner); k != None {
					h := held{r.first(c.Args, env).name, k, text(f) + " returns what may hold an ID"}
					if h.name == "" {
						h.name = text(c)
					}
					if k == Scalar {
						h.kind = Carry
					} else {
						h.kind = Records
					}
					return h
				}
			}
		}
		return held{}
	case slices.Contains(keeping, name) && len(c.Args) > 0:
		if h := r.carrier(c.Args[0], env); h.kind >= ItemsOfMap && h.kind <= ItemsOfRecordValued {
			return h
		}
		if h := r.carrier(c.Args[0], env); h.ok() {
			if element[h.kind] == Carry {
				return held{h.name, Records, h.why}
			}
			return held{h.name, Carry, h.why}
		}
		return r.collection(c.Args, env)
	case slices.Contains(building, name):
		return r.collection(c.Args, env)
	case slices.Contains(arithmetic, name):
		hs := make([]held, len(c.Args))
		for i, a := range c.Args {
			hs[i] = r.carrier(a, env)
		}
		return join(hs...)
	case name == "Min" || name == "Max":
		hs := make([]held, len(c.Args))
		for i, a := range c.Args {
			hs[i] = r.carrier(a, env)
		}
		return derived(join(hs...), element, text(c)+" is an element of what it orders")
	}
	return held{}
}

// returns is what a return statement of body, not of a closure in it,
// gives may hold.
func (r *reader) returns(body *ast.BlockStmt, env map[string]held) Kind {
	return r.returned(body, env).kind
}

// returned is what holds an ID of what the return statements of body,
// not of a closure in it, give.
func (r *reader) returned(body *ast.BlockStmt, env map[string]held) held {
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
	return join(hs...)
}

// -- what tells the IDs apart -------------------------------------------------

func (r *reader) tells(node ast.Node, env map[string]held) (pos token.Pos, how string, found bool) {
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
func variadicArg(e *ast.IndexExpr, env map[string]held) bool {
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

func (r *reader) how(node ast.Node, env map[string]held) string {
	switch n := node.(type) {
	case *ast.BasicLit:
		if s, ok := stringConstant(n); ok && r.values[s] {
			return fmt.Sprintf("the constant %s names one symmetric ID", pythonRepr(s))
		}
	case *ast.BinaryExpr:
		switch {
		case n.Op == token.LSS || n.Op == token.LEQ || n.Op == token.GTR || n.Op == token.GEQ:
			if h := r.first([]ast.Expr{n.X, n.Y}, env); h.ok() {
				return ordered(h, n)
			}
		case isArithmetic(n.Op):
			if h := r.first([]ast.Expr{n.X, n.Y}, env); h.ok() {
				return computed(h, n)
			}
		}
	case *ast.UnaryExpr:
		if n.Op != token.NOT {
			if h := r.carrier(n.X, env); h.ok() {
				return computed(h, n)
			}
		}
	case *ast.IndexExpr:
		if _, ok := stringKey(n.Index); !ok && !variadicArg(n, env) {
			if h := r.scalar(n.X, env); h.ok() {
				return told(h, n)
			}
		}
	case *ast.RangeStmt:
		if h := r.scalar(n.X, env); h.ok() {
			return told(h, n.X)
		}
	case *ast.CallExpr:
		return r.callHow(n, env)
	}
	return ""
}

func (r *reader) callHow(c *ast.CallExpr, env map[string]held) string {
	name, pkg, recv := callee(c)
	h := r.first(c.Args, env)
	if recv != nil {
		switch {
		case slices.Contains(tellingMethods, name):
			if rc := r.carrier(recv, env); rc.ok() {
				return told(rc, c)
			}
			return ""
		case slices.Contains(countingMethods, name), slices.Contains(buildingMethods, name), slices.Contains(elementMethods, name):
			return ""
		}
		if rc := r.carrier(recv, env); rc.ok() {
			h = rc
		}
		if !h.ok() {
			return ""
		}
		return unread(h, name, c)
	}
	if name == "" {
		if !h.ok() {
			return ""
		}
		return unread(h, text(c.Fun), c)
	}
	switch {
	case pkg == "" && env[name].ok():
	case slices.Contains(ordering, name):
		if h.ok() {
			return ordered(h, c)
		}
		return ""
	case sorting[name] != "":
		if h.ok() {
			return sorting[name] + " orders " + h.name + " in " + text(c) + "; " + h.why
		}
		return ""
	case slices.Contains(telling, name) || slices.Contains(tellingPackage, pkg):
		if h.ok() {
			return told(h, c)
		}
		return ""
	case slices.Contains(arithmetic, name):
		hs := make([]held, len(c.Args))
		for i, a := range c.Args {
			hs[i] = r.carrier(a, env)
		}
		if j := join(hs...); j.ok() && (!slices.Contains(collecting, name) || j.kind == Scalar) {
			return computed(j, c)
		}
		return ""
	case name == "Len" && len(c.Args) == 1:
		if s := r.scalar(c.Args[0], env); s.ok() {
			return told(s, c)
		}
		return ""
	case name == "In" && len(c.Args) == 2:
		if s := r.scalar(c.Args[1], env); s.ok() {
			return told(s, c)
		}
		return ""
	case r.defs[name] != nil && (pkg == "" || pkg == "defs"):
		if s := r.summaryOf(r.defs[name], r.kinds(c, env)); s.how != "" {
			return name + " tells the IDs apart: " + s.how
		}
		return ""
	}
	if slices.Contains(iterating, name) && len(c.Args) > 0 {
		if s := r.scalar(c.Args[0], env); s.ok() {
			return told(s, c)
		}
	}
	switch {
	case pkg == "" && env[name].ok():
	case slices.Contains(counting, name), slices.Contains(building, name), slices.Contains(mapping, name),
		name == "Field", name == "Index", name == "Lookup", name == "Values", name == "Get":
		return ""
	}
	if !h.ok() {
		return ""
	}
	return unread(h, name, c)
}

// -- the definitions -------------------------------------------------------------

// kinds are what each argument of the call c may hold.
func (r *reader) kinds(c *ast.CallExpr, env map[string]held) []Kind {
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
	given := func(n string, k Kind) held { return held{n, k, n + " is given what may hold an ID"} }
	for {
		env := map[string]held{}
		for i, k := range kinds {
			switch {
			case i < len(params):
				if k != None {
					env[params[i]] = given(params[i], k)
				}
			case variadic != "":
				arg := fmt.Sprintf("%s[%d]", variadic, i-len(params))
				env[arg] = given(arg, k)
				if j := join(env[variadic], given(variadic, k)); j.ok() {
					env[variadic] = j
				}
			default:
				if k != None {
					for _, p := range params {
						env[p] = given(p, Scalar)
					}
				}
			}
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

func (r *reader) read(fn ast.Node, body *ast.BlockStmt, env map[string]held) summary {
	r.list(fn)
	set := func(id *ast.Ident, h held, why string) {
		if id.Name == "_" || !h.ok() {
			return
		}
		j := join(env[id.Name], h)
		env[id.Name] = held{id.Name, j.kind, why}
	}
	for grown := true; grown; {
		before := kindsOf(env)
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				hs := make([]held, len(n.Rhs))
				for i, e := range n.Rhs {
					hs[i] = r.carrier(e, env)
				}
				h := join(hs...)
				for _, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						set(id, h, id.Name+" is set to "+text(n.Rhs[0])+", where "+h.why)
					}
				}
			case *ast.ValueSpec:
				hs := make([]held, len(n.Values))
				for i, e := range n.Values {
					hs[i] = r.carrier(e, env)
				}
				h := join(hs...)
				for _, id := range n.Names {
					if len(n.Values) > 0 {
						set(id, h, id.Name+" is set to "+text(n.Values[0])+", where "+h.why)
					}
				}
			case *ast.RangeStmt:
				if h := r.carrier(n.X, env); h.ok() {
					if id, ok := n.Value.(*ast.Ident); ok {
						set(id, held{id.Name, element[h.kind], ""}, id.Name+" is an element of "+text(n.X)+", where "+h.why)
					}
				}
			}
			return true
		})
		grown = !maps.Equal(before, kindsOf(env))
	}
	_, how, _ := r.tells(body, env)
	return summary{how: how, returns: r.returns(body, env)}
}

func kindsOf(env map[string]held) map[string]Kind {
	out := make(map[string]Kind, len(env))
	for k, h := range env {
		out[k] = h.kind
	}
	return out
}

func clone(env map[string]held) map[string]held {
	out := make(map[string]held, len(env))
	for k, v := range env {
		out[k] = v
	}
	return out
}

func ordered(h held, n ast.Node) string {
	return h.name + " is ordered by " + text(n) + "; " + h.why
}

func told(h held, n ast.Node) string {
	return h.name + " is read by what tells an ID by its spelling, code or hash, in " + text(n) + "; " + h.why
}

func computed(h held, n ast.Node) string {
	return h.name + " is computed with, as a number is, in " + text(n) + "; " + h.why
}

func unread(h held, fn string, n ast.Node) string {
	return h.name + " is given to " + fn + ", which is neither a definition nor a builtin that keeps the IDs, in " + text(n) + "; " + h.why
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
