// Package enginetest stands in for the engine a test of a page would
// otherwise build. It is apart from webtest, which package web's own tests
// use, for it imports package web.
package enginetest

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
)

// Engine is the Source of an engine that is no WebAssembly, with a glue
// defining Go: what a test of a page that does not run the engine gives in
// place of a built one.
func Engine() engineload.Source {
	return func() (web.Engine, error) {
		return web.Engine{WasmGz: []byte("engine"), Glue: []byte("globalThis.Go = class {};")}, nil
	}
}
