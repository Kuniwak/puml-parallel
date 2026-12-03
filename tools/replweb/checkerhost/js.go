//go:build js && wasm

package checkerhost

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/Kuniwak/puml-parallel/v13/csdf/animation/bmc"
)

// Global finds the host the page sets as globalThis[name] once Python is
// ready: an object whose checker is the bmc.Checker as JSON,
// writeFile(path, text) and remove(path) keep files, and run(args) answers
// the Result as JSON, of the page's own checker. Without it, or before the page sets it, there is no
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

// GlobalFor is the HostFor of the host the page sets as globalThis[name]
// (Global): its methods are given last the checker a session names, as
// JSON, and the page answers with that checker's host, failing when it has
// not loaded it. Without the host, there is none for any checker.
func GlobalFor(name string) HostFor {
	return func(raw json.RawMessage) (Host, error) {
		v := js.Global().Get(name)
		if v.IsUndefined() || v.IsNull() {
			return nil, fmt.Errorf("the page has loaded no checker, so none for %s", raw)
		}
		return jsHost{v: v, raw: string(raw)}, nil
	}
}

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
