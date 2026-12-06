// Package pageload loads what the pages csdfreplweb and csdftutor write
// carry, the engine and the scripts, telling their user what to do when
// they cannot be built.
package pageload

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/dircache"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial"
)

// Caches are where csdfreplweb and csdftutor keep the engine and the
// scripts they build for a page: under the user's cache directory
// (csdfreplweb), or nowhere when the user has none, which only makes them
// build again each time.
func Caches() (engineload.Cache, scriptload.Cache) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return dircache.None[web.Engine], dircache.None[fs.FS]
	}
	root := filepath.Join(dir, "csdfreplweb")
	return engineload.Cached(root), scriptload.Cached(filepath.Join(root, "scripts"))
}

// PageSources are the TypeScript of the scripts of a page of csdfreplweb.
func PageSources() []fs.FS { return []fs.FS{web.ScriptSources()} }

// TutorialSources are the TypeScript of the scripts of a tutorial of
// csdftutor.
func TutorialSources() []fs.FS { return tutorial.ScriptSources() }

// EmbeddedSources are the sources of the scripts of each page a release
// embeds compiled (scriptload.Release).
func EmbeddedSources() [][]fs.FS { return [][]fs.FS{PageSources(), TutorialSources()} }

// Engine is the Source of the engine of a page (engineload.Of): the file
// at path if one is given, else the one the binary embeds, else the one Go
// builds in the working directory, kept by Caches.
func Engine(path string) engineload.Source { return engineIn(path, os.Getwd) }

// engineIn is Engine, the working directory given by getwd.
func engineIn(path string, getwd func() (string, error)) engineload.Source {
	wd, err := getwd()
	if err != nil {
		return func() (web.Engine, error) {
			return web.Engine{}, fmt.Errorf("pageload.Engine: no working directory to build the engine in: %w", err)
		}
	}
	cache, _ := Caches()
	return engineload.Of(path, wd, cache)
}

// Scripts is the Source of the scripts of a page whose TypeScript is
// sources (scriptload.Of): those the binary embeds, else those the tsc
// tscCmd names compiles, kept by Caches.
func Scripts(tscCmd []string, sources []fs.FS) scriptload.Source {
	_, cache := Caches()
	return scriptload.Of(tscCmd, cache, sources...)
}

// LoadEngine is the engine source answers, saying what to do when it
// cannot be built for want of Go, a release binary of command among it.
func LoadEngine(command string, source engineload.Source) (web.Engine, error) {
	engine, err := source()
	if errors.Is(err, engineload.ErrNoGo) {
		return web.Engine{}, noGoError{command, err}
	}
	return engine, err
}

// LoadScripts is the scripts source answers, saying what to do when they
// cannot be compiled for want of tsc, and naming the tsc -tsc-cmd names
// when it is that tsc that failed.
func LoadScripts(source scriptload.Source) (fs.FS, error) {
	scripts, err := source()
	if errors.Is(err, scriptload.ErrNoTsc) {
		return nil, noTscError{err}
	}
	if tscErr := (*scriptload.TscError)(nil); errors.As(err, &tscErr) {
		return nil, tscFailedError{tscErr}
	}
	return scripts, err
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

// tscFailedError names the tsc -tsc-cmd names, which ran and failed, and
// what it wrote.
type tscFailedError struct{ err *scriptload.TscError }

func (e tscFailedError) Error() string {
	return fmt.Sprintf("the tsc -tsc-cmd names, %q, failed: %v: %s", strings.Join(e.err.Cmd, " "), e.err.Err, e.err.Output)
}
func (e tscFailedError) Unwrap() error { return e.err }
func (tscFailedError) UserFacing()     {}

// noGoError says what to do when the engine cannot be built for want of Go.
type noGoError struct {
	command string
	err     error
}

func (e noGoError) Error() string {
	return "the engine of the page is built with the go command, and there is none on the PATH: " +
		"install Go, use a release binary of " + e.command + ", which embeds the engine, " +
		"or give -engine path/to/engine.wasm.gz (attached to every release)"
}
func (e noGoError) Unwrap() error { return e.err }
func (noGoError) UserFacing()     {}
