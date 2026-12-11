package compile

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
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
// (bool), the values of a type (checks.Domain) or a value (*value.Value).
type defsFunction struct {
	params []string
	truth  bool
	domain bool
}

// checksDataModule is the package module of the checks data raw, read from
// file, of the module path of the checker: its Module is the data written
// as code, each FUNCTION it names the function of that name of defs,
// called with the values of its parameters' names (docs/GLUE_COMMANDS.md, Checks
// data and checks code). Data that checks.ReadData refuses, and a FUNCTION
// that is no exported function of defs of named parameters, each
// *value.Value, giving a bool where a truth value is wanted and a
// *value.Value where a value is, are refused.
func checksDataModule(modulePath string, l layout, file string, raw []byte, defs []sourceFile) (checksModule, error) {
	d, err := checks.ReadData(bytes.NewReader(raw))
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
			return checksModule{}, fmt.Errorf("%s names the function %s, which is no exported function of the definitions (package defs) of parameters named *value.Value giving a bool, a checks.Domain or a *value.Value", file, name)
		}
		functions[name] = stub(f)
	}
	m, err := d.Module(functions)
	if err != nil {
		return checksModule{}, fmt.Errorf("%s: %w", file, err)
	}
	described, err := m.Glue()
	if err != nil {
		return checksModule{}, fmt.Errorf("%s: %w", file, err)
	}
	src, err := dataModuleSource(modulePath, l, d, functions)
	if err != nil {
		return checksModule{}, err
	}
	gen := genFile{l.checks.file(ChecksDataFile), []byte(src)}
	env := make([]string, 0, len(d.Environment))
	for k := range d.Environment {
		env = append(env, k)
	}
	sort.Strings(env)
	return checksModule{files: []genFile{gen}, environment: env, sources: []sourceFile{{path: gen.path, file: file, text: gen.content}}, typeValues: typeValuesSource(modulePath, l.defs, d.Types), described: described}, nil
}

// stub is a checks.Function of the shape of f, for Data.Module to check
// that each FUNCTION gives what is wanted of it.
func stub(f defsFunction) checks.Function {
	switch {
	case f.truth:
		return checks.Function{Params: f.params, Truth: func(...*value.Value) bool { return false }}
	case f.domain:
		return checks.Function{Params: f.params, Domain: func() checks.Domain { return checks.Listed() }}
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
		names := importNames(file)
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

func defsFunctionOf(t *ast.FuncType, names fileImports) (defsFunction, bool) {
	var params []string
	for _, field := range t.Params.List {
		if len(field.Names) == 0 || !names.value.isValue(field.Type) {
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
	if names.checks.writes(result, "Domain") {
		return defsFunction{params: params, domain: true}, true
	}
	if names.value.isValue(result) {
		return defsFunction{params: params}, true
	}
	return defsFunction{}, false
}

// fileImports are how a file names the package of the walk's values and
// that of the checks module's schema.
type fileImports struct{ value, checks packageImport }

func importNames(file *ast.File) fileImports {
	return fileImports{value: importOf(file, valuePackage, "value"), checks: importOf(file, checksPackage, "checks")}
}

// packageImport is how a file names a package: by the names it imports it
// as, or unqualified when it imports it with a dot.
type packageImport struct {
	names map[string]bool
	dot   bool
}

// valuePackage, checksPackage, gluePackage, modelPackage, emittedPackage,
// builtinsPackage and corePackage are the import paths of the packages of
// the walk's values, of the checks module's schema, of a binding, of the
// model the drivers read, of the runtime of an emitted model, of what the
// builtins mean and of a diagram, after the module path of the checker.
const (
	valuePackage    = "/csdf/bmc/value"
	checksPackage   = "/csdf/bmc/checks"
	gluePackage     = "/csdf/glue/protocol"
	modelPackage    = "/csdf/bmc/model"
	emittedPackage  = "/csdf/bmc/emitted"
	builtinsPackage = "/csdf/bmc/builtins"
	corePackage     = "/csdf/core"
	// guardtreePackage is that of the truth structure of a guard.
	guardtreePackage = "/csdf/guardtree"
)

// importOf is how file names the package of the import path ending in
// suffix, named name.
func importOf(file *ast.File, suffix, name string) packageImport {
	v := packageImport{names: map[string]bool{}}
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || !strings.HasSuffix(p, suffix) {
			continue
		}
		switch {
		case imp.Name == nil:
			v.names[name] = true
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
func (v packageImport) isValue(t ast.Expr) bool {
	star, ok := t.(*ast.StarExpr)
	return ok && v.writes(star.X, "Value")
}

// names reports whether t is written as the type name of the package as
// the file imports it.
func (v packageImport) writes(t ast.Expr, name string) bool {
	switch x := t.(type) {
	case *ast.SelectorExpr:
		pkg, ok := x.X.(*ast.Ident)
		return ok && v.names[pkg.Name] && x.Sel.Name == name
	case *ast.Ident:
		return v.dot && x.Name == name
	}
	return false
}

// dataModuleSource is the Go source of the package of the checks module
// of l of the checks data d, written as code by checks.Data.WriteModule,
// each FUNCTION of fs called of the definitions of l, of the module path
// of the checker.
func dataModuleSource(modulePath string, l layout, d *checks.Data, fs checks.Functions) (string, error) {
	m, err := d.WriteModule(fs, func(name string, args []string) string {
		return "defs." + name + "(" + strings.Join(args, ", ") + ")"
	})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by the compiler of the Go glue. DO NOT EDIT.\n\npackage %s\n\nimport (\n", l.checks.name)
	if m.UsesDefs {
		fmt.Fprintf(&b, "\t%q\n\n", l.defs.importPath)
	}
	fmt.Fprintf(&b, "\t\"%s%s\"\n", modulePath, checksPackage)
	if m.Glue {
		fmt.Fprintf(&b, "\t\"%s%s\"\n", modulePath, gluePackage)
	}
	if m.Values {
		fmt.Fprintf(&b, "\t\"%s%s\"\n", modulePath, valuePackage)
	}
	b.WriteString(")\n\n// Module is the checks module of the checks data, each function it names\n// the function of the definitions of that name.\n")
	return b.String() + m.Source, nil
}
