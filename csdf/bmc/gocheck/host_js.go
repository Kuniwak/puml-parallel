//go:build js && wasm

package gocheck

import (
	"encoding/json"
	"syscall/js"
)

// Serve sets globalThis[name] to h as a page reads it, an object whose
// writeFile(path, text) and remove(path) keep files and whose run(args),
// args an array of strings, answers the Result as JSON; and keeps the
// program running to answer them.
func Serve(name string, h *Host) {
	host := js.Global().Get("Object").New()
	host.Set("writeFile", js.FuncOf(func(_ js.Value, args []js.Value) any {
		h.WriteFile(args[0].String(), []byte(args[1].String()))
		return nil
	}))
	host.Set("remove", js.FuncOf(func(_ js.Value, args []js.Value) any {
		h.Remove(args[0].String())
		return nil
	}))
	host.Set("run", js.FuncOf(func(_ js.Value, args []js.Value) any {
		words := make([]string, args[0].Length())
		for i := range words {
			words[i] = args[0].Index(i).String()
		}
		out, _ := json.Marshal(h.Run(words)) // a Result always marshals
		return string(out)
	}))
	js.Global().Set(name, host)
	select {}
}
