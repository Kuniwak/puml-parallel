package compile

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Builder builds the executable of a diagram whose atoms are in the Go
// glue: Go is the go command, Cache the directory the executables are
// kept in by the key of what they are built of, Sources the checker's
// sources by their paths in the module ModulePath, and Environ the
// environment the build environment (BuildEnv) is set over, and Target
// what it builds, Native or WebAssembly; Glue, the name and version of
// the glue, which the identity of a model it emits names; Race, whether
// BuildEmitted builds with the race detector (go build -race, with cgo).
type Builder struct {
	Go         string
	Cache      string
	Sources    fs.FS
	ModulePath string
	Environ    []string
	Target     Target
	Glue       string
	Race       bool
}

// Target is what a Builder builds: File, its name in its directory of the
// cache; Env, the variables set over the build environment; Main, the
// source of main.go, of the module path of the checker, the import path
// of the definitions and that of the checks module; and where the module
// puts its packages.
type Target struct {
	File   string
	Env    []string
	Main   string
	layout layout
}

// Native is the executable of the machine the build runs on, and
// WebAssembly the program for a web page (GOOS=js GOARCH=wasm) that sets
// the global gocheck.Global to a gocheck.Host answering csdfirbmc next of
// the files it is given (gocheck.Serve).
var (
	Native      = Target{File: Executable, Main: mainSource, layout: buildLayout()}
	WebAssembly = Target{File: WebAssemblyFile, Env: []string{"GOOS=js", "GOARCH=wasm"}, Main: webAssemblyMainSource, layout: buildLayout()}
)

// Inputs are what an executable is built of: the diagram, as
// csdfpromote -format json prints it, which says where each atom was drawn,
// as a compile error of an atom names it; the directory of the definitions
// (package defs); and Module, the directory of the checks module (package
// module) or the file of the checks data (docs/GLUE_COMMANDS.md, Checks
// data and checks code), each function it names a function of the
// definitions.
type Inputs struct {
	Diagram []byte
	Defs    string
	Module  string
}

// BuildEnv is the environment go build runs in, set over the caller's:
// no module proxy, no other toolchain, no C, no experiment, and each
// variable that tunes the code for an architecture at a fixed value.
var BuildEnv = []string{"GOFLAGS=", "GOPROXY=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOEXPERIMENT=", "GOFIPS140=off",
	"GOAMD64=v1", "GOARM=7", "GOARM64=v8.0", "GO386=sse2", "GOMIPS=hardfloat", "GOMIPS64=hardfloat", "GOPPC64=power8", "GORISCV64=rva20u64", "GOWASM="}

// unset are the variables the build environment leaves out of the
// caller's: the executable is built for the machine it is built on.
var unset = []string{"GOOS", "GOARCH"}

// Executable is the name of the executable in its directory of the cache,
// and WebAssemblyFile that of the WebAssembly.
const (
	Executable      = "csdfirbmc-go"
	WebAssemblyFile = "csdfirbmc-go.wasm"
)

// BuildError is go build refusing the sources: Output is what it said, an
// error of an atom at the line of the diagram it is written at, an error
// of a definition or of the checks module at its own file.
type BuildError struct{ Output string }

func (e *BuildError) Error() string { return "the Go glue does not compile:\n" + e.Output }

// genFile is a file of the generated module: its path in gen/ and its
// content.
type genFile struct {
	path    string
	content []byte
}

// Build is the path of the executable of in: the one in the cache under
// the key of in, or one built there. A build goes in a temporary
// directory beside it, renamed into place once built.
func (b Builder) Build(ctx context.Context, in Inputs) (string, error) {
	if b.Target.File == "" {
		return "", errors.New("compile.Build: no target; give Native or WebAssembly")
	}
	files, err := b.generated(ctx, in)
	if err != nil {
		return "", fmt.Errorf("compile.Build: %w", err)
	}
	return b.built(ctx, files)
}

// built is the path of the executable of the generated files: the one in
// the cache under their key, or one built there.
func (b Builder) built(ctx context.Context, files []genFile) (string, error) {
	version, err := b.goEnv(ctx)
	if err != nil {
		return "", fmt.Errorf("compile.Build: %w", err)
	}
	sources, err := b.sources()
	if err != nil {
		return "", fmt.Errorf("compile.Build: %w", err)
	}
	dir := filepath.Join(b.Cache, key(sources, version, files))
	exe := filepath.Join(dir, b.Target.File)
	if _, err := os.Stat(exe); err == nil {
		return exe, nil
	}
	if err := os.MkdirAll(b.Cache, 0o755); err != nil {
		return "", fmt.Errorf("compile.Build: %w", err)
	}
	tmp, err := os.MkdirTemp(b.Cache, ".tmp-")
	if err != nil {
		return "", fmt.Errorf("compile.Build: %w", err)
	}
	defer os.RemoveAll(tmp)
	if err := b.write(tmp, sources, version, files); err != nil {
		return "", fmt.Errorf("compile.Build: %w", err)
	}
	cmd := exec.CommandContext(ctx, b.Go, "build", "-trimpath", "-o", filepath.Join("..", b.Target.File), ".")
	cmd.Dir = filepath.Join(tmp, "gen")
	cmd.Env = b.environ()
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return "", fmt.Errorf("compile.Build: %w", &BuildError{Output: out.String()})
		}
		return "", fmt.Errorf("compile.Build: %w", err)
	}
	if err := os.Rename(tmp, dir); err != nil {
		if _, statErr := os.Stat(exe); statErr != nil {
			return "", fmt.Errorf("compile.Build: %w", err)
		}
	}
	return exe, nil
}

// environ is b.Environ without unset and with BuildEnv and the variables
// of b.Target set over it.
func (b Builder) environ() []string {
	var out []string
	for _, kv := range b.Environ {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(unset, name) && !slices.ContainsFunc(BuildEnv, func(s string) bool { return strings.HasPrefix(s, name+"=") }) {
			out = append(out, kv)
		}
	}
	return slices.Concat(out, BuildEnv, b.Target.Env)
}

// goVersion is the toolchain of the go command: its Go version, GOOS,
// GOARCH and GOROOT, and, for a development version, which one version
// names many builds of, the SHA-256 of its compiler and linker.
type goVersion struct{ version, goos, goarch, root, tools string }

func (b Builder) goEnv(ctx context.Context) (goVersion, error) {
	cmd := exec.CommandContext(ctx, b.Go, "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOROOT", "GOTOOLDIR")
	cmd.Env = b.environ()
	out, err := cmd.Output()
	if err != nil {
		return goVersion{}, fmt.Errorf("%s env: %w", b.Go, err)
	}
	var env struct{ GOVERSION, GOOS, GOARCH, GOROOT, GOTOOLDIR string }
	if err := json.Unmarshal(out, &env); err != nil {
		return goVersion{}, fmt.Errorf("%s env -json: %w", b.Go, err)
	}
	v := goVersion{version: env.GOVERSION, goos: env.GOOS, goarch: env.GOARCH, root: env.GOROOT}
	if strings.Contains(env.GOVERSION, "devel") {
		h := sha256.New()
		for _, tool := range []string{"compile", "link"} {
			bs, err := os.ReadFile(filepath.Join(env.GOTOOLDIR, tool))
			if err != nil {
				return goVersion{}, err
			}
			h.Write(bs)
		}
		v.tools = hex.EncodeToString(h.Sum(nil))
	}
	return v, nil
}

// WasmExec is the wasm_exec.js of b's go command, which runs what it
// builds for WebAssembly: lib/wasm/wasm_exec.js of its GOROOT, where Go
// keeps it since 1.24, older than the Go go.mod requires.
func (b Builder) WasmExec(ctx context.Context) ([]byte, error) {
	v, err := b.goEnv(ctx)
	if err != nil {
		return nil, fmt.Errorf("compile.WasmExec: %w", err)
	}
	bs, err := os.ReadFile(filepath.Join(v.root, "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return nil, fmt.Errorf("compile.WasmExec: %w", err)
	}
	return bs, nil
}

// sources are the checker's sources but its tests, by path, sorted.
func (b Builder) sources() ([]genFile, error) {
	var out []genFile
	err := fs.WalkDir(b.Sources, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(p, "_test.go") {
			return err
		}
		bs, err := fs.ReadFile(b.Sources, p)
		out = append(out, genFile{p, bs})
		return err
	})
	return out, err
}

// generated are the files of gen/ but go.mod: the definitions and the
// checks module, each from the line of its own file, or the checks module
// written of the checks data (checksDataModule), the atoms but those its
// environment declares (EnvironmentOf), and main.go.
func (b Builder) generated(ctx context.Context, in Inputs) ([]genFile, error) {
	defs, err := packageFiles(in.Defs, b.Target.layout.defs, b.importable)
	if err != nil {
		return nil, err
	}
	module, err := b.moduleOf(ctx, b.Target.layout, in.Module, defs)
	if err != nil {
		return nil, err
	}
	atoms, err := AtomsOf(bytes.NewReader(in.Diagram))
	if err != nil {
		return nil, err
	}
	inputs, err := InputsOf(bytes.NewReader(in.Diagram))
	if err != nil {
		return nil, err
	}
	files, _, err := b.assembled(b.Target, defs, module, atoms, inputs)
	return files, err
}

// assembled are the files of gen/ but go.mod: defs, module, the types of
// module (typesFiles), the atoms but those its environment declares,
// with inputs, and main.go of target; and the atoms as written.
func (b Builder) assembled(target Target, defs []sourceFile, module checksModule, atoms []Atom, inputs []Input) ([]genFile, GeneratedAtoms, error) {
	atoms = slices.DeleteFunc(slices.Clone(atoms), func(a Atom) bool { return slices.Contains(module.environment, a.Function) })
	generated, err := GenerateAtoms(atoms, inputs)
	if err != nil {
		return nil, GeneratedAtoms{}, err
	}
	l := target.layout
	out := slices.Concat(generatedFrom(defs), []genFile{{l.defs.file(AtomsFile), generated.Source}}, typesFiles(b.ModulePath, l, module.types), module.files,
		[]genFile{{l.checks.file(SourcesFile), []byte(sourcesSource(b.ModulePath, l.checks, module.sources, defs))}})
	return append(out, genFile{"main.go", []byte(fmt.Sprintf(target.Main, b.ModulePath, l.defs.importPath, l.checks.importPath))}), generated, nil
}

// checksModule is the package module of gen/: its files, the keys of its
// environment, its sources, which symmetry reduction reads, its types,
// and, of checks data, what the walk reads of it (described), which the
// labels of an emitted model's edges are made of.
type checksModule struct {
	files       []genFile
	environment []string
	sources     []sourceFile
	types       map[string]checks.TypeList
	described   glue.Checks
}

// moduleOf is the checks module at at: the package module of a directory,
// or the one written of the checks data of a file.
func (b Builder) moduleOf(ctx context.Context, l layout, at string, defs []sourceFile) (checksModule, error) {
	info, err := os.Stat(at)
	if err != nil {
		return checksModule{}, err
	}
	if !info.IsDir() {
		raw, err := os.ReadFile(at)
		if err != nil {
			return checksModule{}, err
		}
		abs, err := filepath.Abs(at)
		if err != nil {
			return checksModule{}, err
		}
		return checksDataModule(b.ModulePath, l, abs, raw, defs)
	}
	environment, err := EnvironmentOf(at)
	if err != nil {
		return checksModule{}, err
	}
	files, err := packageFiles(at, l.checks, b.importable)
	if err != nil {
		return checksModule{}, err
	}
	types, err := b.dumpedTypes(ctx, defs, files)
	if err != nil {
		return checksModule{}, err
	}
	return checksModule{files: generatedFrom(files), environment: environment, sources: files, types: types}, nil
}

// SourcesFile is the name of the file of the checks module's package that
// gives its files and those of the definitions (sourcesSource).
const SourcesFile = "csdf_sources.go"

// sourcesSource is the file of the package of the checks module, p, of
// the module path of the checker, whose CsdfSources gives the files of
// the module and CsdfDefsSources those of the definitions: what symmetry
// reduction reads (inprocess.Module.TellsApart and AtomTellsApart).
func sourcesSource(modulePath string, p goPackage, module, defs []sourceFile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by the compiler of the Go glue. DO NOT EDIT.\n\npackage %s\n\nimport \"%s/csdf/bmc/inprocess\"\n", p.name, modulePath)
	for _, fn := range []struct {
		name, doc string
		files     []sourceFile
	}{{"CsdfSources", "the files of the checks module", module}, {"CsdfDefsSources", "the files of the definitions", defs}} {
		fmt.Fprintf(&b, "\n// %s are %s.\nfunc %s() []inprocess.Source {\n\treturn []inprocess.Source{\n", fn.name, fn.doc, fn.name)
		for _, f := range fn.files {
			fmt.Fprintf(&b, "\t\t{Path: %s, Text: %s},\n", strconv.Quote(f.file), strconv.Quote(string(f.text)))
		}
		b.WriteString("\t}\n}\n")
	}
	return b.String()
}

// mainSource is main.go, of the module path of the checker, the import
// path of the definitions and that of the checks module.
const mainSource = `// Code generated by the compiler of the Go glue. DO NOT EDIT.

package main

import (
	"os"

	"%[2]s"
	"%[3]s"

	"%[1]s/csdf/bmc/gocheck"
	"%[1]s/csdf/bmc/inprocess"
)

func main() {
	os.Exit(gocheck.Main(os.Args[1:], os.Stdout, os.Stderr, defs.CsdfAtoms(), inprocess.Module{Checks: module.Module(), Sources: module.CsdfSources(), Defs: module.CsdfDefsSources()}))
}
`

// webAssemblyMainSource is main.go of the WebAssembly, of the module path
// of the checker, the import path of the definitions and that of the
// checks module.
const webAssemblyMainSource = `// Code generated by the compiler of the Go glue. DO NOT EDIT.

package main

import (
	"%[2]s"
	"%[3]s"

	"%[1]s/csdf/bmc/gocheck"
	"%[1]s/csdf/bmc/inprocess"
)

func main() {
	gocheck.Serve(gocheck.Global, gocheck.NewHost(defs.CsdfAtoms(), inprocess.Module{Checks: module.Module(), Sources: module.CsdfSources(), Defs: module.CsdfDefsSources()}))
}
`

// FileError is a directory of Go sources the compiler cannot take: Dir
// and why.
type FileError struct{ Dir, Reason string }

func (e *FileError) Error() string { return e.Dir + ": " + e.Reason }

// sourceFile is a Go file of a package the compiler reads: where it goes
// under gen/, the file it is read from, and its text.
type sourceFile struct {
	path, file string
	text       []byte
}

// generatedFrom are files, each preceded by a //line directive naming the
// file it is read from, so that a compile error names the file as
// written.
func generatedFrom(files []sourceFile) []genFile {
	out := make([]genFile, len(files))
	for i, f := range files {
		out[i] = genFile{f.path, slices.Concat([]byte(fmt.Sprintf("//line %s:1\n", f.file)), f.text)}
	}
	return out
}

// packageFiles are the Go files of dir but its tests, each in the
// directory of p by its name (goFiles).
func packageFiles(dir string, p goPackage, importable func(string) bool) ([]sourceFile, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		paths = append(paths, filepath.Join(abs, name))
	}
	return goFiles(dir, paths, p, importable)
}

// goFiles are the Go files of paths, each in the directory of p by its
// name, from where, which an error names; a file of a name the compiler
// writes, an import importable refuses, and no file at all are refused.
func goFiles(where string, paths []string, p goPackage, importable func(string) bool) ([]sourceFile, error) {
	var out []sourceFile
	for _, file := range paths {
		abs, err := filepath.Abs(file)
		if err != nil {
			return nil, err
		}
		name := filepath.Base(abs)
		if name == AtomsFile || name == SourcesFile {
			return nil, &FileError{Dir: where, Reason: fmt.Sprintf("%s is the name of a file the compiler writes; rename it", name)}
		}
		bs, err := os.ReadFile(abs)
		if err != nil {
			return nil, err
		}
		if err := checkImports(abs, bs, importable); err != nil {
			return nil, err
		}
		out = append(out, sourceFile{p.file(name), abs, bs})
	}
	if len(out) == 0 {
		return nil, &FileError{Dir: where, Reason: fmt.Sprintf("no Go file of the package %s", p.name)}
	}
	return out, nil
}

// key is the key of an executable in the cache: the SHA-256 of the
// checker's sources, the toolchain (goVersion), the build
// environment and the generated files, each with its length.
func key(sources []genFile, v goVersion, files []genFile) string {
	h := sha256.New()
	field := func(s []byte) { fmt.Fprintf(h, "%d:", len(s)); h.Write(s) }
	for _, f := range sources {
		field([]byte(f.path))
		field(f.content)
	}
	field([]byte(v.version + " " + v.goos + " " + v.goarch + " " + v.root + " " + v.tools))
	field([]byte(strings.Join(BuildEnv, " ")))
	for _, f := range files {
		field([]byte(f.path))
		field(f.content)
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// write writes the sources into dir/checker, with their go.mod, and the
// generated module into dir/gen.
func (b Builder) write(dir string, sources []genFile, v goVersion, files []genFile) error {
	goLine := strings.TrimPrefix(v.version, "go")
	checker := slices.Concat(sources, []genFile{{"go.mod", []byte(fmt.Sprintf("module %s\n\ngo %s\n", b.ModulePath, goLine))}})
	gen := slices.Concat(files, []genFile{{"go.mod", []byte(fmt.Sprintf("module %s\n\ngo %s\n\nrequire %s %s\n\nreplace %s => ../checker\n", generatedModule, goLine, b.ModulePath, placeholderVersion(b.ModulePath), b.ModulePath))}})
	for sub, fs := range map[string][]genFile{"checker": checker, "gen": gen} {
		for _, f := range fs {
			p := filepath.Join(dir, sub, filepath.FromSlash(f.path))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(p, f.content, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// placeholderVersion is a version of the module path p, whose directory
// replaces it: v0.0.0, or vN.0.0 of a path ending in its major version vN.
func placeholderVersion(p string) string {
	major := path.Base(p)
	if len(major) > 1 && major[0] == 'v' && strings.Trim(major[1:], "0123456789") == "" {
		return major + ".0.0"
	}
	return "v0.0.0"
}

// ImportError is an import of Path, at File:Line, of a package the build
// has not: the build reads no module proxy, and has the standard library,
// the checker's sources and the definitions alone.
type ImportError struct {
	File string
	Line int
	Path string
}

func (e *ImportError) Error() string {
	return fmt.Sprintf("%s:%d: %s is no package of the standard library, of the checker or of the definitions; the Go glue builds with these alone", e.File, e.Line, e.Path)
}

// importable says whether the build has the package of the import path p:
// a package of the standard library, csdfgo's, or one of the checker's
// sources.
func (b Builder) importable(p string) bool {
	first, _, _ := strings.Cut(p, "/")
	if !strings.Contains(first, ".") {
		return true
	}
	rel, ok := strings.CutPrefix(p, b.ModulePath+"/")
	if !ok {
		return false
	}
	entries, err := fs.ReadDir(b.Sources, rel)
	return err == nil && slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return strings.HasSuffix(e.Name(), ".go") })
}

// checkImports refuses an import of the Go source src, of the file file,
// that importable says the build has not.
func checkImports(file string, src []byte, importable func(string) bool) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ImportsOnly)
	if err != nil {
		return err
	}
	for _, spec := range f.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return err
		}
		if !importable(p) {
			return &ImportError{File: file, Line: fset.Position(spec.Pos()).Line, Path: p}
		}
	}
	return nil
}
