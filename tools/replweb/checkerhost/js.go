//go:build js && wasm

package checkerhost

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/Kuniwak/puml-parallel/v11/csdf/animation/bmc"
)

// Global finds the host the page sets as globalThis[name] once Python is
// ready: an object whose checker is the bmc.Checker as JSON,
// writeFile(path, text) and remove(path) keep files, and run(args) answers
// the Result as JSON, each given last the checker it is asked for, as JSON,
// when a session names its own (Keyed). Without it, or before the page sets it, there is no
// host.
func Global(name string) Find {
	return func() (Host, bmc.Checker, bool) {
		v := js.Global().Get(name)
		if v.IsUndefined() || v.IsNull() {
			return nil, bmc.Checker{}, false
		}
		var c bmc.Checker
		if err := json.Unmarshal([]byte(v.Get("checker").String()), &c); err != nil {
			return nil, bmc.Checker{}, false
		}
		return jsHost{v: v}, c, true
	}
}

// jsHost is the host v, asked for the checker raw, or for its own when raw
// is empty.
type jsHost struct {
	v   js.Value
	raw string
}

// For is the host v asked for the checker raw.
func (h jsHost) For(raw json.RawMessage) Host { return jsHost{v: h.v, raw: string(raw)} }

// call calls the method of h's host with args and, when it is asked for a
// checker, the checker.
func (h jsHost) call(method string, args ...any) (js.Value, error) {
	if h.raw != "" {
		args = append(args, h.raw)
	}
	return call(h.v, method, args...)
}

func (h jsHost) WriteFile(path string, data []byte) error {
	_, err := h.call("writeFile", path, string(data))
	return err
}

func (h jsHost) Remove(path string) error {
	_, err := h.call("remove", path)
	return err
}

func (h jsHost) Run(args []string) (Result, error) {
	words := make([]any, len(args))
	for i, a := range args {
		words[i] = a
	}
	out, err := h.call("run", words)
	if err != nil {
		return Result{}, err
	}
	var r Result
	if err := json.Unmarshal([]byte(out.String()), &r); err != nil {
		return Result{}, fmt.Errorf("the page's Python answered something that is not a result: %w", err)
	}
	return r, nil
}

// call calls v's method, an exception it throws becoming an error.
func call(v js.Value, method string, args ...any) (out js.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("the page's Python failed: %v", r)
		}
	}()
	return v.Call(method, args...), nil
}
