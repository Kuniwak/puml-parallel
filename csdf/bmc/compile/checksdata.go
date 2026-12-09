package compile

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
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
	src := dataModuleSource(modulePath, raw, d.Functions(), found)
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
// data raw, naming functions of found.
func dataModuleSource(modulePath string, raw []byte, functions []string, found map[string]defsFunction) string {
	var b strings.Builder
	b.WriteString("// Code generated by the compiler of the Go glue. DO NOT EDIT.\n\npackage module\n\nimport (\n")
	if len(functions) > 0 {
		b.WriteString("\t\"csdfgo/defs\"\n\n")
	}
	fmt.Fprintf(&b, "\t\"%s/csdf/bmc/checks\"\n", modulePath)
	if len(functions) > 0 {
		fmt.Fprintf(&b, "\t\"%s/csdf/bmc/value\"\n", modulePath)
	}
	b.WriteString(")\n\n// data is the checks data the compiler read.\nconst data = " + strconv.Quote(string(raw)) + "\n\n")
	b.WriteString("// Module gives the checks module of the checks data, each function it\n// names the function of the definitions of that name.\nfunc Module() checks.Module {\n")
	b.WriteString("\td, err := checks.ReadData([]byte(data))\n\tif err != nil {\n\t\tpanic(err) // the compiler read the data\n\t}\n")
	b.WriteString("\tm, err := d.Module(checks.Functions{\n")
	for _, name := range functions {
		f := found[name]
		args := make([]string, len(f.params))
		quoted := make([]string, len(f.params))
		for i, p := range f.params {
			args[i] = fmt.Sprintf("args[%d]", i)
			quoted[i] = strconv.Quote(p)
		}
		call := fmt.Sprintf("defs.%s(%s)", name, strings.Join(args, ", "))
		if f.truth {
			fmt.Fprintf(&b, "\t\t%q: {Params: []string{%s}, Truth: func(args ...*value.Value) bool { return %s }},\n", name, strings.Join(quoted, ", "), call)
		} else {
			fmt.Fprintf(&b, "\t\t%q: {Params: []string{%s}, Value: func(args ...*value.Value) *value.Value { return %s }},\n", name, strings.Join(quoted, ", "), call)
		}
	}
	b.WriteString("\t})\n\tif err != nil {\n\t\tpanic(err) // the compiler checked the functions\n\t}\n\treturn m\n}\n")
	return b.String()
}
