package csdfreplwebcmd

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	pumlparallel "github.com/Kuniwak/puml-parallel/v11"
	"github.com/Kuniwak/puml-parallel/v11/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/Kuniwak/puml-parallel/v11/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v11/tools/replweb"
)

// GoGlueOf is the Go glue o gives for the diagram d of the file file,
// compiled to WebAssembly as csdfbmc go compiles it, and kept in the same
// cache (csdfbmc-go under $CSDFBMC_CACHE, else the user cache directory),
// with the wasm_exec.js of the go command that built it and checker,
// which asks it; env reads the environment.
func GoGlueOf(o GoGlueOptions, checker bmc.Checker, d *core.Diagram, file string, env func(string) string) (*replweb.GoGlue, error) {
	goCmd, err := csdfbmc.GoCommand(o.Go, env)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	diagram, err := core.MarshalDiagram(d)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	b := compile.Builder{Go: goCmd, Cache: filepath.Join(csdfbmc.CacheRoot(env), "csdfbmc-go"), Sources: pumlparallel.CheckerSources,
		ModulePath: pumlparallel.ModulePath, Environ: os.Environ(), Target: compile.WebAssembly}
	wasm, err := b.Build(compile.Inputs{Diagram: diagram, File: file, Defs: o.Defs, Module: o.Module})
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	bs, err := os.ReadFile(wasm)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	glue, err := wasmExec(goCmd)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	if _, err := w.Write(bs); err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	return &replweb.GoGlue{WasmGz: gz.Bytes(), Glue: glue, Checker: checker}, nil
}

// wasmExec is the wasm_exec.js of the go command goCmd, which runs what it
// builds for WebAssembly: under lib/wasm of its GOROOT, or under misc/wasm
// before Go 1.24.
func wasmExec(goCmd string) ([]byte, error) {
	cmd := exec.Command(goCmd, "env", "GOROOT")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s env GOROOT: %w", goCmd, err)
	}
	root := strings.TrimSpace(string(out))
	for _, dir := range []string{"lib", "misc"} {
		bs, err := os.ReadFile(filepath.Join(root, dir, "wasm", "wasm_exec.js"))
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return bs, err
		}
	}
	return nil, fmt.Errorf("no wasm_exec.js under %s", root)
}
