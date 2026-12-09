package compile

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
)

// example is the Go glue's version of examples/csdfirbmc/printer_retry_formal.
const example = "../../../examples/csdfirbmc/printer_retry_go"

// exampleDiagram is the diagram of the example.
var exampleDiagram = filepath.Join(example, "printer_retry_go.json")

// cacheRoot is the directory the tests of this package build in, removed
// after them.
var cacheRoot string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "compile-test-")
	if err != nil {
		panic(err)
	}
	cacheRoot = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// builder is a Builder of the go on the PATH caching in the directory
// cache; a test under -short, which builds nothing, is skipped.
func builder(t testing.TB, cache string) Builder {
	t.Helper()
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	return Builder{Go: goCmd, Cache: cache, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ(), Target: Native}
}

// inputs are the Inputs of the diagram JSON diagram with the example's
// source, definitions and checks module, the module that of module when
// not "".
func inputs(t testing.TB, diagram, module string) Inputs {
	t.Helper()
	in, err := readInputs(diagram, module)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

// readInputs is inputs giving back the error, for a sync.Once to keep: a
// t.Fatal inside one would mark it done with no executable and no error.
func readInputs(diagram, module string) (Inputs, error) {
	data, err := os.ReadFile(diagram)
	if err != nil {
		return Inputs{}, err
	}
	if module == "" {
		module = filepath.Join(example, "checks.json")
	}
	return Inputs{Diagram: data, File: filepath.Join(example, "printer_retry_go.puml"), Defs: filepath.Join(example, "defs"), Module: module}, nil
}

// shared is the executable of the example, built once for every test
// that runs it.
var shared struct {
	once sync.Once
	exe  string
	err  error
}

func exampleExecutable(t testing.TB) string {
	t.Helper()
	b := builder(t, filepath.Join(cacheRoot, "shared"))
	shared.once.Do(func() { shared.exe, shared.err = buildOnce(t.Context(), b, exampleDiagram, "") })
	if shared.err != nil {
		t.Fatal(shared.err)
	}
	return shared.exe
}

func TestBuildCompilesAnExecutableThatWalksTheDiagram(t *testing.T) {
	// Execute
	exe := exampleExecutable(t)

	// Assert
	out, _ := exec.Command(exe, exampleDiagram).Output()
	if !strings.HasPrefix(string(out), "states: 2830\n") {
		t.Errorf("the executable printed %q", out)
	}
}

func TestBuildFindsTheExecutableBuiltOfTheSameInputs(t *testing.T) {
	// Setup
	exe := exampleExecutable(t)
	b := builder(t, filepath.Join(cacheRoot, "shared"))

	// Execute
	again, err := b.Build(t.Context(), inputs(t, exampleDiagram, ""))

	// Assert
	if err != nil || again != exe {
		t.Errorf("a second Build gave %q, %v; want the executable built, %q", again, err, exe)
	}
}

func TestBuildReportsACompileErrorOfAnAtomWhereTheAtomIsWritten(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	in := inputs(t, "testdata/undefined/diagram.json", "")

	// Execute
	_, err := b.Build(t.Context(), in)

	// Assert
	var be *BuildError
	if !errors.As(err, &be) {
		t.Fatalf("err = %v, want a BuildError", err)
	}
	abs, _ := filepath.Abs(in.File)
	if !strings.Contains(be.Output, abs+":19:") || !strings.Contains(be.Output, "NO_SUCH_NAME") {
		t.Errorf("want the error at %s:19, got:\n%s", abs, be.Output)
	}
	entries, _ := os.ReadDir(b.Cache)
	for _, e := range entries {
		t.Errorf("a failed build left %s", e.Name())
	}
}

func TestBuildLeavesAnAtomENVIRONMENTDeclaresToTheEnvironment(t *testing.T) {
	// Setup: the guard of 補充 is no Go, and the module gives it.
	b := builder(t, filepath.Join(cacheRoot, "environment"))
	diagram := "testdata/environment/diagram.json"

	// Execute
	exe, err := b.Build(t.Context(), inputs(t, diagram, "testdata/environment/module"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command(exe, diagram).Output()
	if !strings.HasPrefix(string(out), "states: 2830\n") {
		t.Errorf("the executable printed %q", out)
	}
}

func TestBuildCompilesWebAssemblyWhenAskedApartFromTheExecutable(t *testing.T) {
	// Setup
	exe := exampleExecutable(t)
	b := builder(t, filepath.Join(cacheRoot, "shared"))
	b.Target = WebAssembly

	// Execute
	wasm, err := b.Build(t.Context(), inputs(t, exampleDiagram, ""))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(wasm) != WebAssemblyFile || filepath.Dir(wasm) == filepath.Dir(exe) {
		t.Errorf("Build() = %q, want %s in a directory apart from %q", wasm, WebAssemblyFile, exe)
	}
	bs, err := os.ReadFile(wasm)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(bs), "\x00asm") {
		t.Errorf("%s is no WebAssembly module", wasm)
	}
}

func TestWasmExecIsTheGlueOfTheGoCommandUnderLibWasm(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	root, err := exec.Command(b.Go, "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := b.WasmExec(t.Context())

	// Assert
	if err != nil || string(got) != string(want) {
		t.Errorf("WasmExec() = %d bytes, %v; want the %d of lib/wasm/wasm_exec.js", len(got), err, len(want))
	}
}

// buildOnce is the executable b builds of the diagram and module, as
// readInputs reads them, or the error of either.
func buildOnce(ctx context.Context, b Builder, diagram, module string) (string, error) {
	in, err := readInputs(diagram, module)
	if err != nil {
		return "", err
	}
	return b.Build(ctx, in)
}
