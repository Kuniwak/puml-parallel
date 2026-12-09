package web

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// GoGlueFiles are the Go glue as csdfirbmc go takes it: the directories
// of the definitions (Defs, package defs) and of the checks module
// (Module, package module), the go command that builds them (Go, or ""
// for $CSDFBMC_GO, else go on the PATH), and where they are kept built
// (Cache).
type GoGlueFiles struct {
	Defs, Module, Go, Cache string
}

// BuildGoGlue is the Go glue o gives for the diagram d of the file file,
// which a compile error of an atom names, built by GoGlueOf with checker:
// the go command chosen by o.Go and env, run in environ.
func BuildGoGlue(ctx context.Context, o GoGlueFiles, checker bmc.Checker, d *core.Diagram, file string, env cli.EnvFunc, environ []string) (*GoGlue, error) {
	goCmd, err := gluelaunch.GoCommand(o.Go, env)
	if err != nil {
		return nil, err
	}
	diagram, err := core.MarshalDiagram(d)
	if err != nil {
		return nil, err
	}
	b := compile.Builder{Go: goCmd, Cache: o.Cache, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
		Environ: environ, Target: compile.WebAssembly}
	return GoGlueOf(ctx, b, compile.Inputs{Diagram: diagram, File: file, Defs: o.Defs, Module: o.Module}, checker)
}

// GoGlueOf is the Go glue a page carries: in built by b, whose target is
// compile.WebAssembly, gzipped, with the wasm_exec.js of b's go command,
// and the checker the engine asks it with.
func GoGlueOf(ctx context.Context, b compile.Builder, in compile.Inputs, checker bmc.Checker) (*GoGlue, error) {
	wasm, err := b.Build(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("web.GoGlueOf: %w", err)
	}
	bs, err := os.ReadFile(wasm)
	if err != nil {
		return nil, fmt.Errorf("web.GoGlueOf: %w", err)
	}
	glue, err := b.WasmExec(ctx)
	if err != nil {
		return nil, fmt.Errorf("web.GoGlueOf: %w", err)
	}
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	if _, err := w.Write(bs); err != nil {
		return nil, fmt.Errorf("web.GoGlueOf: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("web.GoGlueOf: %w", err)
	}
	return &GoGlue{WasmGz: gz.Bytes(), Glue: glue, Checker: checker}, nil
}
