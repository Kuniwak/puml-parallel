package compile

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// ChecksDataFile is the name of the file of the checks module's package
// the compiler writes of checks data (checksDataModule).
const ChecksDataFile = "csdf_checks.go"

// defsFunction is a function of the definitions the checks data may name:
// its parameters, the names it reads, and whether it gives a truth value
// (bool) or a value (*value.Value).
type defsFunction struct {
	params []string
	truth  bool
}

// checksDataModule is the package module of the checks data raw, read from
// file, of the module path of the checker: its Module reads the data and
// gives each FUNCTION it names the function of that name of defs, called
// with the values of its parameters' names (docs/GLUE_COMMANDS.md, Checks
// data and checks code). Data that checks.ReadData refuses, and a FUNCTION
// that is no exported function of defs of named parameters, each
// *value.Value, giving a bool where a truth value is wanted and a
// *value.Value where a value is, are refused.
func checksDataModule(modulePath, file string, raw []byte, defs []sourceFile) (checksModule, error) {
	d, err := checks.ReadData(raw)
	if err != nil {
		return checksModule{}, fmt.Errorf("%s: %w", file, err)
	}
	found, err := defsFunctions(defs)
	if err != nil {
		return checksModule{}, err
	}
	functions := checks.Functions{}
	for _, name := range d.Functions() {
		f, ok := found[name]
		if !ok {
			return checksModule{}, fmt.Errorf("%s names the function %s, which is no exported function of the definitions (package defs) of parameters named *value.Value giving a bool or a *value.Value", file, name)
		}
		functions[name] = stub(f)
	}
	m, err := d.Module(functions)
	if err != nil {
		return checksModule{}, fmt.Errorf("%s: %w", file, err)
	}
	src, err := dataModuleSource(modulePath, d, found)
	if err != nil {
		return checksModule{}, err
	}
	gen := genFile{path.Join("module", ChecksDataFile), []byte(src)}
	env := make([]string, 0, len(d.Environment))
	for k := range d.Environment {
		env = append(env, k)
	}
	sort.Strings(env)
	return checksModule{files: []genFile{gen}, environment: env, sources: []sourceFile{{path: gen.path, file: file, text: gen.content}}, types: m.TypeLists()}, nil
}

// stub is a checks.Function of the shape of f, for Data.Module to check
// that each FUNCTION gives what is wanted of it.
func stub(f defsFunction) checks.Function {
	if f.truth {
		return checks.Function{Params: f.params, Truth: func(...*value.Value) bool { return false }}
	}
	return checks.Function{Params: f.params, Value: func(...*value.Value) *value.Value { return value.Null }}
}

// DefsFunctions are the functions of the definitions, the Go files paths,
// that the checks data may name, by name, each of the names of its
// parameters and of a body of its shape giving no meaning: what Data.Module
// checks the data against and the names each reads.
func DefsFunctions(paths []string) (checks.Functions, error) {
	files := make([]sourceFile, len(paths))
	for i, p := range paths {
		bs, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("compile.DefsFunctions: %w", err)
		}
		files[i] = sourceFile{file: p, text: bs}
	}
	found, err := defsFunctions(files)
	if err != nil {
		return nil, fmt.Errorf("compile.DefsFunctions: %w", err)
	}
	out := checks.Functions{}
	for name, f := range found {
		out[name] = stub(f)
	}
	return out, nil
}

// defsFunctions are the exported functions of defs the checks data may
// name, by name.
func defsFunctions(defs []sourceFile) (map[string]defsFunction, error) {
	out := map[string]defsFunction{}
	fset := token.NewFileSet()
	for _, f := range defs {
		file, err := parser.ParseFile(fset, f.file, f.text, 0)
		if err != nil {
			return nil, err
		}
		names := valueNames(file)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			if df, ok := defsFunctionOf(fn.Type, names); ok {
				out[fn.Name.Name] = df
			}
		}
	}
	return out, nil
}

func defsFunctionOf(t *ast.FuncType, names valueImport) (defsFunction, bool) {
	var params []string
	for _, field := range t.Params.List {
		if len(field.Names) == 0 || !names.isValue(field.Type) {
			return defsFunction{}, false
		}
		for _, n := range field.Names {
			params = append(params, n.Name)
		}
	}
	if t.Results == nil || len(t.Results.List) != 1 || len(t.Results.List[0].Names) > 1 {
		return defsFunction{}, false
	}
	result := t.Results.List[0].Type
	if id, ok := result.(*ast.Ident); ok && id.Name == "bool" {
		return defsFunction{params: params, truth: true}, true
	}
	if names.isValue(result) {
		return defsFunction{params: params}, true
	}
	return defsFunction{}, false
}

// valueImport is how a file names the package of the walk's values: by
// the names it imports it as, or unqualified when it imports it with a dot.
type valueImport struct {
	names map[string]bool
	dot   bool
}

// valuePackage is the import path of the package of the walk's values,
// after the module path of the checker.
const valuePackage = "/csdf/bmc/value"

func valueNames(file *ast.File) valueImport {
	v := valueImport{names: map[string]bool{}}
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || !strings.HasSuffix(p, valuePackage) {
			continue
		}
		switch {
		case imp.Name == nil:
			v.names["value"] = true
		case imp.Name.Name == ".":
			v.dot = true
		default:
			v.names[imp.Name.Name] = true
		}
	}
	return v
}

// isValue reports whether t is written *value.Value, value the package of
// the walk's values as the file imports it.
func (v valueImport) isValue(t ast.Expr) bool {
	star, ok := t.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch x := star.X.(type) {
	case *ast.SelectorExpr:
		pkg, ok := x.X.(*ast.Ident)
		return ok && v.names[pkg.Name] && x.Sel.Name == "Value"
	case *ast.Ident:
		return v.dot && x.Name == "Value"
	}
	return false
}

// dataModuleSource is the Go source of the package module of the checks
// data d, written as code (docs/GO_GLUE.md, Checks data as code): its
// Module builds the checks module of literal values and domains, each
// FUNCTION d names called of the definitions found, so that nothing reads
// the data at run time and the package holds no variable.
func dataModuleSource(modulePath string, d *checks.Data, found map[string]defsFunction) (string, error) {
	var b strings.Builder
	b.WriteString("func Module() checks.Module {\n\treturn checks.Module{\n\t\tTypes: map[string]checks.Domain{\n")
	for _, name := range slices.Sorted(maps.Keys(d.Types)) {
		fmt.Fprintf(&b, "\t\t\t%q: %s,\n", name, d.Types[name].GoExpr())
	}
	b.WriteString("\t\t},\n")
	if len(d.Symmetric) > 0 {
		fmt.Fprintf(&b, "\t\tSymmetric: %s,\n", goStrings(d.Symmetric))
	}
	if len(d.Ghosts) > 0 {
		b.WriteString("\t\tGhosts: []checks.Ghost{\n")
		for _, g := range d.Ghosts {
			var updates []string
			for _, ev := range slices.Sorted(maps.Keys(g.Updates)) {
				f := found[g.Updates[ev]]
				updates = append(updates, fmt.Sprintf("%q: {Reads: %s, Fn: func(b glue.Binding) *value.Value { return %s }}", ev, goStrings(f.params), boundCall(g.Updates[ev], f)))
			}
			fmt.Fprintf(&b, "\t\t\t{Name: %q, Initial: %s, Updates: map[string]checks.Update{%s}},\n", g.Name, value.GoExpr(g.Initial), strings.Join(updates, ", "))
		}
		b.WriteString("\t\t},\n")
	}
	if len(d.Invariants) > 0 {
		b.WriteString("\t\tInvariants: []checks.Invariant{\n")
		for _, inv := range d.Invariants {
			f := found[inv.Holds]
			fmt.Fprintf(&b, "\t\t\t{Name: %q, Reads: %s, Holds: func(b glue.Binding) bool { return %s }},\n", inv.Name, goStrings(f.params), boundCall(inv.Holds, f))
		}
		b.WriteString("\t\t},\n")
	}
	b.WriteString("\t\tEnvironment: map[string]checks.Given{\n")
	for _, name := range slices.Sorted(maps.Keys(d.Environment)) {
		fmt.Fprintf(&b, "\t\t\t%q: %s,\n", name, givenGoExpr(d.Environment[name], found))
	}
	b.WriteString("\t\t},\n\t}\n}\n")
	body := b.String()
	used, err := selectorsUsed(body)
	if err != nil {
		return "", err
	}
	var head strings.Builder
	head.WriteString("// Code generated by the compiler of the Go glue. DO NOT EDIT.\n\npackage module\n\nimport (\n")
	if used["defs"] {
		head.WriteString("\t\"csdfgo/defs\"\n\n")
	}
	fmt.Fprintf(&head, "\t\"%s/csdf/bmc/checks\"\n", modulePath)
	for _, pkg := range []string{"glue", "value"} {
		if used[pkg] {
			fmt.Fprintf(&head, "\t\"%s%s\"\n", modulePath, map[string]string{"glue": "/csdf/glue", "value": valuePackage}[pkg])
		}
	}
	head.WriteString(")\n\n// Module is the checks module of the checks data, each function it names\n// the function of the definitions of that name.\n")
	return head.String() + body, nil
}

// boundCall is the call of the function name of the definitions, f, of the
// values a binding b gives its parameters.
func boundCall(name string, f defsFunction) string {
	args := make([]string, len(f.params))
	for i, p := range f.params {
		args[i] = fmt.Sprintf("b[%q]", p)
	}
	return fmt.Sprintf("defs.%s(%s)", name, strings.Join(args, ", "))
}

// givenGoExpr is a Go expression of how given gives a function of the
// environment, a FUNCTION called of its arguments in order.
func givenGoExpr(given checks.DataGiven, found map[string]defsFunction) string {
	call := func(name string) string {
		args := make([]string, len(found[name].params))
		for i := range args {
			args[i] = fmt.Sprintf("args[%d]", i)
		}
		return fmt.Sprintf("defs.%s(%s)", name, strings.Join(args, ", "))
	}
	switch {
	case given.Truth != nil:
		return fmt.Sprintf("checks.Truth(%t)", *given.Truth)
	case given.Decide != "":
		return "checks.Decide(func(args ...*value.Value) bool { return " + call(given.Decide) + " })"
	case given.Apply != "":
		return "checks.Apply(func(args ...*value.Value) *value.Value { return " + call(given.Apply) + " })"
	}
	return "checks.Leave()"
}

// goStrings is a Go expression of ss, never nil, as checks.Data.Module
// gives a function of no parameters Reads.
func goStrings(ss []string) string {
	return fmt.Sprintf("%#v", append([]string{}, ss...))
}

// selectorsUsed are the names of the packages the Go declarations src
// select of, which a generated file imports.
func selectorsUsed(src string) (map[string]bool, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+src, 0)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}
		return true
	})
	return used, nil
}
