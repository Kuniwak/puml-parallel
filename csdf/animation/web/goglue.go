package web

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
)

// GoGlueOf is the Go glue a page carries: in built by b, whose target is
// compile.WebAssembly, gzipped, with the wasm_exec.js of b's go command,
// and the checker the engine asks it with.
func GoGlueOf(b compile.Builder, in compile.Inputs, checker bmc.Checker) (*GoGlue, error) {
	wasm, err := b.Build(in)
	if err != nil {
		return nil, fmt.Errorf("web.GoGlueOf: %w", err)
	}
	bs, err := os.ReadFile(wasm)
	if err != nil {
		return nil, fmt.Errorf("web.GoGlueOf: %w", err)
	}
	glue, err := b.WasmExec()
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
