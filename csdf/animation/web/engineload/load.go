package engineload

import (
	"errors"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

// Load is the engine source answers, saying what to do when it
// cannot be built for want of Go.
func Load(source Source) (web.Engine, error) {
	engine, err := source()
	if errors.Is(err, ErrNoGo) {
		return web.Engine{}, noGoError{err}
	}
	return engine, err
}

// noGoError says what to do when the engine cannot be built for want of Go.
type noGoError struct{ err error }

func (e noGoError) Error() string {
	return "the engine of the page is built with the go command, and there is none on the PATH: " +
		"install Go, use a release binary of csdfreplweb, which embeds the engine, " +
		"or give -engine path/to/engine.wasm.gz (attached to every release)"
}
func (e noGoError) Unwrap() error { return e.err }
func (noGoError) UserFacing()     {}
