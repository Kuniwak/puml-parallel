// Package webtest stands in for what a test of a page would otherwise
// compile.
package webtest

import (
	"io/fs"
	"testing/fstest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
)

// Scripts is the Source of a script of each of names, each a comment
// naming itself: what a test of a page that does not run the scripts
// gives in place of compiled ones.
func Scripts(names []string) scriptload.Source {
	return func() (fs.FS, error) {
		scripts := fstest.MapFS{}
		for _, name := range names {
			scripts[name] = &fstest.MapFile{Data: []byte("// " + name + "\n")}
		}
		return scripts, nil
	}
}

// Engine is the Source of an engine that is no WebAssembly, with a glue
// defining Go: what a test of a page that does not run the engine gives in
// place of a built one.
func Engine() engineload.Source {
	return func() (web.Engine, error) {
		return web.Engine{WasmGz: []byte("engine"), Glue: []byte("globalThis.Go = class {};")}, nil
	}
}
