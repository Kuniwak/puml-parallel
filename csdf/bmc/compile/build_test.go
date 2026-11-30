package compile

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v9"
)

// example is the Go glue's version of examples/bmc/printer_retry_formal.
const example = "../../../examples/bmc/printer_retry_go"

func builder(t *testing.T) Builder {
	t.Helper()
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	return Builder{Go: goCmd, Cache: t.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ()}
}

func exampleInputs(t *testing.T) Inputs {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(example, "printer_retry_go.json"))
	if err != nil {
		t.Fatal(err)
	}
	return Inputs{Diagram: data, File: filepath.Join(example, "printer_retry_go.puml"), Defs: filepath.Join(example, "defs"), Module: filepath.Join(example, "module")}
}

func TestBuildCompilesAnExecutableThatWalksTheDiagram(t *testing.T) {
	// Setup
	b := builder(t)
	in := exampleInputs(t)

	// Execute
	exe, err := b.Build(in)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command(exe, filepath.Join(example, "printer_retry_go.json")).Output()
	if !strings.HasPrefix(string(out), "states: 2616\n") {
		t.Errorf("the executable printed %q", out)
	}
	again, err := b.Build(in)
	if err != nil || again != exe {
		t.Errorf("a second Build gave %q, %v; want the executable built, %q", again, err, exe)
	}
}

func TestBuildReportsACompileErrorOfAnAtomWhereTheAtomIsWritten(t *testing.T) {
	// Setup
	b := builder(t)
	in := exampleInputs(t)
	in.Diagram = []byte(strings.Replace(string(in.Diagram), "REFILLS", "NO_SUCH_NAME", -1))

	// Execute
	_, err := b.Build(in)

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
	b := builder(t)
	in := exampleInputs(t)
	in.Diagram = []byte(strings.NewReplacer(`", REFILLS)"`, `", REFILLS))"`, `"Lt($_0, REFILLS)"`, `"Lt($_0, REFILLS))"`).Replace(string(in.Diagram)))
	src, err := os.ReadFile(filepath.Join(in.Module, "module.go"))
	if err != nil {
		t.Fatal(err)
	}
	module := t.TempDir()
	given := strings.Replace(string(src), "\t\tGhosts: []checks.Ghost{",
		"\t\tEnvironment: map[string]checks.Given{\"Lt($_0, REFILLS))\": checks.Decide(func(args ...*value.Value) bool { return Lt(args[0], REFILLS) })},\n\t\tGhosts: []checks.Ghost{", 1)
	if err := os.WriteFile(filepath.Join(module, "module.go"), []byte(given), 0o644); err != nil {
		t.Fatal(err)
	}
	in.Module = module
	diagram := filepath.Join(t.TempDir(), "d.json")
	if err := os.WriteFile(diagram, in.Diagram, 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	exe, err := b.Build(in)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command(exe, diagram).Output()
	if !strings.HasPrefix(string(out), "states: 2616\n") {
		t.Errorf("the executable printed %q", out)
	}
}
