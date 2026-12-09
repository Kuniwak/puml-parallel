package compile

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// BenchmarkWalkCompiled runs the executable of printer_retry_go, a
// process per walk, its start and the reading of the diagram included.
func BenchmarkWalkCompiled(b *testing.B) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		b.Skip("go is not on the PATH")
	}
	data, err := os.ReadFile(filepath.Join(example, "printer_retry_go.json"))
	if err != nil {
		b.Fatal(err)
	}
	builder := Builder{Go: goCmd, Cache: b.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ(), Target: Native}
	exe, err := builder.Build(b.Context(), Inputs{Diagram: data, File: filepath.Join(example, "printer_retry_go.puml"), Defs: filepath.Join(example, "defs"), Module: filepath.Join(example, "checks.json")})
	if err != nil {
		b.Fatal(err)
	}
	diagram := filepath.Join(example, "printer_retry_go.json")
	for b.Loop() {
		if err := exec.Command(exe, diagram).Run(); err != nil {
			if _, ok := err.(*exec.ExitError); !ok {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkWalkPythonSide walks printer_retry_formal in this process with
// the atoms answered by csdfbmc.serve, the side process started once.
func BenchmarkWalkPythonSide(b *testing.B) {
	python := pythontest.Require(b)
	data, err := os.ReadFile("../explore/testdata/printer_retry_formal.json")
	if err != nil {
		b.Fatal(err)
	}
	m, err := explore.Load(data)
	if err != nil {
		b.Fatal(err)
	}
	checks := "examples/csdfirbmc/printer_retry_formal_checks.py"
	cmd := exec.Command(python, "-E", "-s", "-B", "-m", "csdfbmc.serve", "--checks", checks, "csdfbmc.python_glue", checks)
	cmd.Dir = "../../.."
	side, err := glue.Start(cmd)
	if err != nil {
		b.Fatal(err)
	}
	defer side.Close()
	c, err := side.Checks()
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := explore.Run(m, c, explore.Cached(side), explore.Options{MaxStates: report.DefaultMaxStates}); err != nil {
			b.Fatal(err)
		}
	}
}
