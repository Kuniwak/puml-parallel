// Package pageload loads what a page tool's page carries, the engine and
// the scripts, saying what the tool takes instead when the go command or
// tsc that would build them is not there.
package pageload

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
)

// Engine is the engine source answers; without the go command to build it,
// the error says what tool, the page tool, takes instead.
func Engine(tool string, source engineload.Source) (web.Engine, error) {
	engine, err := source()
	if errors.Is(err, engineload.ErrNoGo) {
		return web.Engine{}, noGoError{tool: tool, err: err}
	}
	return engine, err
}

// Scripts is the scripts source answers; without tsc to compile them, the
// error says what to do, and a tsc that fails is named as -tsc-cmd's.
func Scripts(source scriptload.Source) (fs.FS, error) {
	scripts, err := source()
	if errors.Is(err, scriptload.ErrNoTsc) {
		return nil, noTscError{err}
	}
	if err != nil {
		return nil, fmt.Errorf("the tsc -tsc-cmd names: %w", err)
	}
	return scripts, nil
}

// noTscError says what to do when the scripts cannot be compiled for want
// of tsc.
type noTscError struct{ err error }

func (e noTscError) Error() string {
	return "the scripts of the page are compiled by tsc, and there is none to run: " +
		"install TypeScript (npm install -g typescript), name its tsc with -tsc-cmd, " +
		"or use a release binary, which embeds the scripts"
}
func (e noTscError) Unwrap() error { return e.err }
func (noTscError) UserFacing()     {}

// noGoError says what to do when the engine cannot be built for want of Go.
type noGoError struct {
	tool string
	err  error
}

func (e noGoError) Error() string {
	return "the engine of the page is built with the go command, and there is none on the PATH: " +
		"install Go, use a release binary of " + e.tool + ", which embeds the engine, " +
		"or give -engine path/to/engine.wasm.gz (attached to every release)"
}
func (e noGoError) Unwrap() error { return e.err }
func (noGoError) UserFacing()     {}
