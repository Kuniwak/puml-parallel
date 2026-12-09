//go:build js && wasm

// Command engine is the exploration engine of the web page compiled to
// WebAssembly: it holds the sessions in the browser and answers the page's
// requests as protoserver.HandleJSON does. It sets globalThis.csdfreplEngine to
// an object whose handle(requestJSON) returns the response JSON. A session
// suggests values when the page has set globalThis.csdfreplChecker, the
// checker that runs csdfirbmc next (checkerhost.Global), by the time it starts:
// with the checker its session_new names, else with the one
// csdfreplChecker holds.
package main

import (
	"strings"
	"syscall/js"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto/protoserver"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/checkerhost"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func main() {
	checker := checkerhost.Global("csdfreplChecker")
	service := protoserver.NewService(version.Version, false, protoserver.AnyEnvironment, checkerhost.Suggesters(checker), web.Lift, core.AsWritten).WithCheckers(checkerhost.CheckerSuggesters(checkerhost.GlobalFor("csdfreplChecker")))
	handle := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return `{"ok":false,"error":"handle takes one request"}`
		}
		return string(protoserver.HandleJSON(service, strings.NewReader(args[0].String())))
	})
	engine := js.Global().Get("Object").New()
	engine.Set("handle", handle)
	js.Global().Set("csdfreplEngine", engine)
	select {}
}
