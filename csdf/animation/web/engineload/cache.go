package engineload

import (
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/dircache"
)

// Cache keeps the engines Go built (dircache).
type Cache = dircache.Cache[web.Engine]

// Cached is the Cache keeping engines under dir/<key> (dircache.Dir), each
// as engine.wasm.gz and its wasm_exec.js.
func Cached(dir string) Cache { return dircache.Dir(dir, readKept, writeKept) }

func readKept(dir string) (web.Engine, error) {
	gz, err := os.ReadFile(filepath.Join(dir, "engine.wasm.gz"))
	if err != nil {
		return web.Engine{}, err
	}
	glue, err := os.ReadFile(filepath.Join(dir, "wasm_exec.js"))
	if err != nil {
		return web.Engine{}, err
	}
	return web.Engine{WasmGz: gz, Glue: glue}, nil
}

func writeKept(engine web.Engine, dir string) error {
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "wasm_exec.js"), engine.Glue, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "engine.wasm.gz"), engine.WasmGz, 0o644)
}
