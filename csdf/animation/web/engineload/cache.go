package engineload

import (
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

// Cache is the Source of what src gives, kept under the key key() answers,
// so that src is asked only for a key not kept before.
type Cache func(key func() (string, error), src Source) Source

// NoCache keeps nothing: it is src itself.
func NoCache(_ func() (string, error), src Source) Source { return src }

// Cached is the Cache keeping engines under dir/<key>. An engine kept
// there that cannot be read is built again, and one that cannot be kept
// is only built again the next time.
func Cached(dir string) Cache {
	return func(key func() (string, error), src Source) Source {
		return func() (web.Engine, error) {
			k, err := key()
			if err != nil {
				return web.Engine{}, err
			}
			kept := filepath.Join(dir, k)
			if engine, ok := readKept(kept); ok {
				return engine, nil
			}
			engine, err := src()
			if err != nil {
				return web.Engine{}, err
			}
			keep(engine, kept)
			return engine, nil
		}
	}
}

func readKept(dir string) (web.Engine, bool) {
	gz, err := os.ReadFile(filepath.Join(dir, "engine.wasm.gz"))
	if err != nil {
		return web.Engine{}, false
	}
	glue, err := os.ReadFile(filepath.Join(dir, "wasm_exec.js"))
	if err != nil {
		return web.Engine{}, false
	}
	return web.Engine{WasmGz: gz, Glue: glue}, true
}

func keep(engine web.Engine, dir string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "wasm_exec.js"), engine.Glue, 0o644)
	_ = os.WriteFile(filepath.Join(dir, "engine.wasm.gz"), engine.WasmGz, 0o644)
}
