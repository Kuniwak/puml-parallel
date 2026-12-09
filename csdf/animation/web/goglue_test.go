package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

func TestGoGlueOfIsTheWebAssemblyTheBuilderBuildsGzippedWithItsGlue(t *testing.T) {
	// Setup
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	b := compile.Builder{Go: goCmd, Cache: t.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
		Environ: os.Environ(), Target: compile.WebAssembly}
	example := "../../../examples/csdfirbmc/printer_retry_go"
	diagram, err := os.ReadFile(filepath.Join(example, "printer_retry_go.json"))
	if err != nil {
		t.Fatal(err)
	}
	in := compile.Inputs{Diagram: diagram, File: filepath.Join(example, "printer_retry_go.puml"), Defs: filepath.Join(example, "defs"), Module: filepath.Join(example, "checks.json")}
	checker := bmc.Checker{GoModule: in.Module}

	// Execute
	glue, err := GoGlueOf(t.Context(), b, in, checker)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(glue.WasmGz))
	if err != nil {
		t.Fatal(err)
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(r, head); err != nil || string(head) != "\x00asm" {
		t.Errorf("the WebAssembly starts with %q, %v", head, err)
	}
	if !strings.Contains(string(glue.Glue), "globalThis.Go") || glue.Checker.GoModule != checker.GoModule {
		t.Errorf("glue = %.40q, checker %+v", glue.Glue, glue.Checker)
	}
}

func TestBuildGoGlueBuildsInTheEnvironmentItIsGiven(t *testing.T) {
	// Setup: a go command that records $MARK and fails.
	goCmd, recorded := gluetest.EnvRecordingGo(t, "MARK")
	example := "../../../examples/csdfirbmc/printer_retry_go"
	_, d, err := ReadPage(filepath.Join(example, "printer_retry_go.puml"), Lift, core.AsWritten)
	if err != nil {
		t.Fatal(err)
	}
	o := GoGlueFiles{Defs: filepath.Join(example, "defs"), Module: filepath.Join(example, "checks.json"), Go: goCmd, Cache: t.TempDir()}

	// Execute
	_, err = BuildGoGlue(t.Context(), o, bmc.Checker{GoModule: o.Module}, d, "printer_retry_go.puml", cli.NewEnvFunc(nil), []string{"MARK=given"})

	// Assert
	mark, readErr := recorded()
	if err == nil || readErr != nil || mark != "given" {
		t.Errorf("err = %v, $MARK %q (%v); want an error and %q", err, mark, readErr, "given")
	}
}
