// Package engineload gives the exploration engine a page of package web
// carries: from a file, embedded in the binary, or built by the Go
// toolchain from the module's source.
package engineload

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

// Source gives an engine.
type Source func() (web.Engine, error)

// File is the Source that reads the engine from path, a WebAssembly file
// either gzipped or not, run by the wasm_exec.js csdfreplweb bundles.
func File(path string) Source {
	return func() (web.Engine, error) {
		bs, err := os.ReadFile(path)
		if err != nil {
			return web.Engine{}, fmt.Errorf("engineload.File: %w", err)
		}
		gz, err := asGzippedWasm(bs)
		if err != nil {
			return web.Engine{}, fmt.Errorf("engineload.File: %w", fmt.Errorf("%s: %w", path, err))
		}
		glue, err := web.BundledWasmExec()
		if err != nil {
			return web.Engine{}, fmt.Errorf("engineload.File: %w", err)
		}
		return web.Engine{WasmGz: gz, Glue: glue}, nil
	}
}

func asGzippedWasm(bs []byte) ([]byte, error) {
	switch {
	case bytes.HasPrefix(bs, []byte{0x1f, 0x8b}):
		return bs, nil
	case bytes.HasPrefix(bs, []byte("\x00asm")):
		return Gzip(bs)
	default:
		return nil, errors.New("not a WebAssembly file, gzipped or not")
	}
}

// Gzip compresses bs with no name or time in the header, so the same input
// gives the same bytes.
func Gzip(bs []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(bs); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Choose is the Source a page takes its engine from: the file at path if
// one is given, else release (Release).
func Choose(path string, release Source) Source {
	if path != "" {
		return File(path)
	}
	return release
}

// Of is the Source of the engine a page carries: the file at path, gzipped
// or not, else the one the binary embeds (Release), else the one the go
// command builds in environ, as os.Environ gives one, in the working
// directory getwd answers (Builder), kept by cache. Only that building
// needs a working directory.
func Of(path string, environ []string, getwd func() (string, error), cache Cache) Source {
	return Choose(path, Release(func() (web.Engine, error) {
		wd, err := getwd()
		if err != nil {
			return web.Engine{}, fmt.Errorf("engineload.Of: no working directory to build the engine in: %w", err)
		}
		return Builder{Go: ExecGo{Environ: environ}, Module: ThisModule(), WorkDir: wd, Cache: cache}.Source()()
	}))
}
